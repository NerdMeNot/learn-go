// A pretend kubelet. Everything else in this cluster is real; this is the one part that isn't.
//
// It registers a node called "pretend" and, for every pod the scheduler puts there, it waits a
// couple of seconds and tells the API server the pod is running. It starts no containers. When
// somebody asks for a pod's logs it makes up a line every three seconds, and when the pod is deleted it
// ends those logs, the way a real kubelet would. A pod annotated pretend/crash is reported as
// crash-looping.
package main

import (
	"bytes"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"io"
	"log"
	"math/big"
	"net"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"
)

const (
	api  = "https://127.0.0.1:6443"
	dir  = "/var/lib/rancher/k3s/server/tls/"
	node = "pretend"
)

var client *http.Client

func call(method, path, contentType string, body any) (int, []byte) {
	var r io.Reader
	if body != nil {
		b, _ := json.Marshal(body)
		r = bytes.NewReader(b)
	}
	req, _ := http.NewRequest(method, api+path, r)
	req.Header.Set("Content-Type", contentType)
	resp, err := client.Do(req)
	if err != nil {
		return 0, []byte(err.Error())
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, b
}

type m = map[string]any

func nodeStatus() m {
	now := time.Now().UTC().Format(time.RFC3339)
	room := m{"cpu": "8", "memory": "8Gi", "pods": "110"}
	return m{"status": m{
		"capacity": room, "allocatable": room,
		"addresses":       []m{{"type": "InternalIP", "address": "127.0.0.1"}},
		"daemonEndpoints": m{"kubeletEndpoint": m{"Port": 10250}},
		"conditions": []m{{"type": "Ready", "status": "True", "reason": "Pretending",
			"message": "a pretend kubelet is pretending", "lastHeartbeatTime": now}},
	}}
}

type pod struct {
	born    time.Time
	running bool
	gone    chan struct{} // closed when the pod is deleted
}

var (
	mu   sync.Mutex
	pods = map[string]*pod{} // namespace/name
)

func sync1() {
	code, b := call("GET", "/api/v1/pods?fieldSelector=spec.nodeName%3D"+node, "", nil)
	if code != 200 {
		return
	}
	var list struct {
		Items []struct {
			Metadata struct {
				Name, Namespace   string
				Annotations       map[string]string
				DeletionTimestamp *string
			}
			Spec struct {
				Containers []struct{ Name, Image string }
			}
		}
	}
	json.Unmarshal(b, &list)
	for _, it := range list.Items {
		key := it.Metadata.Namespace + "/" + it.Metadata.Name
		path := "/api/v1/namespaces/" + it.Metadata.Namespace + "/pods/" + it.Metadata.Name
		mu.Lock()
		p := pods[key]
		if p == nil {
			p = &pod{born: time.Now(), gone: make(chan struct{})}
			pods[key] = p
		}
		mu.Unlock()
		switch {
		case it.Metadata.DeletionTimestamp != nil:
			mu.Lock()
			select {
			case <-p.gone:
			default:
				close(p.gone)
			}
			mu.Unlock()
			call("DELETE", path+"?gracePeriodSeconds=0", "", nil)
		case !p.running && time.Since(p.born) > 2*time.Second:
			now := time.Now().UTC().Format(time.RFC3339)
			ready := "True"
			var cs []m
			for _, c := range it.Spec.Containers {
				s := m{"name": c.Name, "image": c.Image, "imageID": "", "ready": true, "started": true,
					"restartCount": 0, "state": m{"running": m{"startedAt": now}}}
				if it.Metadata.Annotations["pretend/crash"] != "" {
					ready = "False"
					s["ready"], s["started"], s["restartCount"] = false, false, 7
					s["state"] = m{"waiting": m{"reason": "CrashLoopBackOff"}}
					s["lastState"] = m{"terminated": m{"exitCode": 1, "reason": "Error", "finishedAt": now}}
				}
				cs = append(cs, s)
			}
			code, out := call("PATCH", path+"/status", "application/merge-patch+json", m{"status": m{
				"phase": "Running", "startTime": now, "containerStatuses": cs,
				"conditions": []m{{"type": "PodScheduled", "status": "True"}, {"type": "Initialized", "status": "True"},
					{"type": "ContainersReady", "status": ready}, {"type": "Ready", "status": ready}},
			}})
			if code == 200 {
				mu.Lock()
				p.running = true
				mu.Unlock()
			} else {
				log.Printf("status %s: %d %s", key, code, out)
			}
		}
	}
}

var chatter = []string{"GET /orders 200", "GET /healthz 200", "POST /orders 201", "GET /orders/17 200", "GET /products 200"}

func logs(w http.ResponseWriter, r *http.Request) {
	part := strings.Split(strings.TrimPrefix(r.URL.Path, "/containerLogs/"), "/")
	if len(part) != 3 {
		http.NotFound(w, r)
		return
	}
	mu.Lock()
	p := pods[part[0]+"/"+part[1]]
	ok := p != nil && p.running
	mu.Unlock()
	if !ok {
		http.Error(w, fmt.Sprintf("container %q in pod %q is waiting to start: ContainerCreating", part[2], part[1]), http.StatusBadRequest)
		return
	}
	w.Header().Set("Content-Type", "text/plain")
	line := func(s string) {
		fmt.Fprintf(w, "%s %s\n", time.Now().UTC().Format("15:04:05"), s)
		w.(http.Flusher).Flush()
	}
	line("listening on :8080")
	if r.URL.Query().Get("follow") != "true" {
		return
	}
	tick := time.NewTicker(3 * time.Second)
	defer tick.Stop()
	for i := 0; ; i++ {
		select {
		case <-r.Context().Done():
			return
		case <-p.gone:
			line("got SIGTERM, shutting down")
			return
		case <-tick.C:
			line(chatter[i%len(chatter)])
		}
	}
}

// cert makes a serving certificate signed by the cluster's CA, so the API server will talk to us.
func cert() tls.Certificate {
	ca, err := tls.LoadX509KeyPair(dir+"server-ca.crt", dir+"server-ca.key")
	if err != nil {
		log.Fatal(err)
	}
	parent, err := x509.ParseCertificate(ca.Certificate[0])
	if err != nil {
		log.Fatal(err)
	}
	key, _ := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	der, err := x509.CreateCertificate(rand.Reader, &x509.Certificate{
		SerialNumber: big.NewInt(2), Subject: pkix.Name{CommonName: node},
		NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().Add(24 * time.Hour),
		IPAddresses: []net.IP{net.IPv4(127, 0, 0, 1)}, DNSNames: []string{node},
		ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
	}, parent, &key.PublicKey, ca.PrivateKey)
	if err != nil {
		log.Fatal(err)
	}
	return tls.Certificate{Certificate: [][]byte{der}, PrivateKey: key}
}

func main() {
	admin, err := tls.LoadX509KeyPair(dir+"client-admin.crt", dir+"client-admin.key")
	if err != nil {
		log.Fatal(err)
	}
	caPEM, _ := os.ReadFile(dir + "server-ca.crt")
	roots := x509.NewCertPool()
	for block, rest := pem.Decode(caPEM); block != nil; block, rest = pem.Decode(rest) {
		if c, err := x509.ParseCertificate(block.Bytes); err == nil {
			roots.AddCert(c)
		}
	}
	client = &http.Client{Timeout: 5 * time.Second, Transport: &http.Transport{
		TLSClientConfig: &tls.Config{RootCAs: roots, Certificates: []tls.Certificate{admin}}}}

	srv := &http.Server{Addr: "127.0.0.1:10250", Handler: http.HandlerFunc(logs),
		TLSConfig: &tls.Config{Certificates: []tls.Certificate{cert()}}}
	go func() { log.Fatal(srv.ListenAndServeTLS("", "")) }()

	if code, out := call("POST", "/api/v1/nodes", "application/json", m{"metadata": m{"name": node}}); code != 201 && code != 409 {
		log.Fatalf("registering the node: %d %s", code, out)
	}
	var beat time.Time
	for {
		if time.Since(beat) > 5*time.Second {
			if code, _ := call("PATCH", "/api/v1/nodes/"+node+"/status", "application/merge-patch+json", nodeStatus()); code == 200 {
				beat = time.Now()
			}
		}
		sync1()
		time.Sleep(300 * time.Millisecond)
	}
}
