package main

import (
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

// fakeAPI is just enough of the Kubernetes API for k's commands. It is an
// ordinary HTTP server, which is the point: k only needs the server to speak HTTP.
func fakeAPI() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v1/namespaces/{ns}/pods", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("watch") == "true" {
			w.Header().Set("Content-Type", "application/json")
			fmt.Fprintln(w, `{"type":"ADDED","object":{"metadata":{"name":"api-7598f8cf97-bw9jt"},"status":{"phase":"Running"}}}`)
			w.(http.Flusher).Flush()
			<-r.Context().Done() // a watch stays open
			return
		}
		if sel := r.URL.Query().Get("labelSelector"); sel != "" {
			w.Header().Set("Content-Type", "application/json")
			if sel == "app=api" && r.PathValue("ns") == "default" {
				fmt.Fprint(w, `{"items":[{"metadata":{"name":"api-7598f8cf97-bw9jt"}}]}`)
			} else {
				fmt.Fprint(w, `{"items":[]}`)
			}
			return
		}
		rows := [][]any{
			{"api-7598f8cf97-bw9jt", "1/1", "Running", 0, "3d"},
			{"emails-5c9d-x2x7q", "0/1", "CrashLoopBackOff", 7, "3d"},
		}
		if r.PathValue("ns") == "staging" {
			rows = [][]any{{"api-6b7f5d7d56-q4wtc", "1/1", "Running", 0, "20m"}}
		}
		type row struct {
			Cells []any `json:"cells"`
		}
		table := map[string]any{"columnDefinitions": []map[string]any{
			{"name": "Name"}, {"name": "Ready"}, {"name": "Status"}, {"name": "Restarts"}, {"name": "Age"}, {"name": "IP", "priority": 1},
		}}
		var out []row
		for _, cells := range rows {
			out = append(out, row{cells})
		}
		table["rows"] = out
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(table)
	})
	mux.HandleFunc("GET /api/v1/namespaces/{ns}/pods/{pod}/log", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, "12:00:00 listening on :8080")
		if r.URL.Query().Get("follow") == "true" {
			w.(http.Flusher).Flush()
			<-r.Context().Done()
		}
	})
	mux.HandleFunc("PATCH /apis/apps/v1/namespaces/{ns}/deployments/{name}", func(w http.ResponseWriter, r *http.Request) {
		if r.PathValue("name") != "api" {
			w.WriteHeader(http.StatusNotFound)
			fmt.Fprintf(w, `{"message":"deployments.apps %q not found"}`, r.PathValue("name"))
			return
		}
		fmt.Fprint(w, `{}`)
	})
	return mux
}

// kubeconfigFor writes a kubeconfig that points at the test server and trusts its certificate.
func kubeconfigFor(dir string, srv *httptest.Server) (string, error) {
	ca := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: srv.Certificate().Raw})
	cfg := fmt.Sprintf(`current-context: test
contexts: [{name: test, context: {cluster: test, user: test}}]
clusters: [{name: test, cluster: {server: %s, certificate-authority-data: %s}}]
users: [{name: test, user: {}}]
`, srv.URL, base64.StdEncoding.EncodeToString(ca))
	path := filepath.Join(dir, "kubeconfig")
	return path, os.WriteFile(path, []byte(cfg), 0o600)
}

func newFakeCluster(t *testing.T) (kubeconfig string) {
	t.Helper()
	srv := httptest.NewTLSServer(fakeAPI())
	t.Cleanup(srv.Close)
	path, err := kubeconfigFor(t.TempDir(), srv)
	if err != nil {
		t.Fatal(err)
	}
	return path
}
