package main

import (
	"fmt"
	"io"
	"net"
	"net/http"
	"strconv"
	"strings"

	"github.com/quic-go/quic-go/http3"

	"example.com/lab/selfsigned"
)

func main() {
	serverTLS, clientTLS := selfsigned.New()

	pc, err := net.ListenPacket("udp", "127.0.0.1:0")
	if err != nil {
		panic(err)
	}
	port := pc.LocalAddr().(*net.UDPAddr).Port

	mux := http.NewServeMux()
	var srv *http3.Server
	mux.HandleFunc("/hello", func(w http.ResponseWriter, r *http.Request) {
		// Nothing adds Alt-Svc for you: the handler asks for it.
		if err := srv.SetQUICHeaders(w.Header()); err != nil {
			panic(err)
		}
		fmt.Fprintf(w, "hello over %s\n", r.Proto)
	})
	srv = &http3.Server{TLSConfig: serverTLS, Handler: mux}
	go srv.Serve(pc)
	defer srv.Close()

	// A normal *http.Client, with an HTTP/3 transport underneath.
	tr := &http3.Transport{TLSClientConfig: clientTLS}
	defer tr.Close()
	client := &http.Client{Transport: tr}

	resp, err := client.Get("https://127.0.0.1:" + strconv.Itoa(port) + "/hello")
	if err != nil {
		panic(err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)

	fmt.Println("status:  ", resp.Status)
	fmt.Println("proto:   ", resp.Proto)
	fmt.Println("alt-svc: ", strings.ReplaceAll(resp.Header.Get("Alt-Svc"), strconv.Itoa(port), "PORT"))
	fmt.Print("body:     ", string(body))
}
