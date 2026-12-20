// Is the server open to anybody who can reach this machine? Ask it from the machine's own network address.
package main

import (
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
)

func status(url, key string) string {
	req, _ := http.NewRequest(http.MethodGet, url, nil)
	if key != "" {
		req.Header.Set("Authorization", "Bearer "+key)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err.Error()
	}
	defer resp.Body.Close()
	return resp.Status
}

func main() {
	addrs, err := net.InterfaceAddrs()
	if err != nil {
		log.Fatal(err)
	}
	for _, a := range addrs {
		ip, ok := a.(*net.IPNet)
		if !ok || ip.IP.IsLoopback() || ip.IP.To4() == nil {
			continue
		}
		url := fmt.Sprintf("http://%s:8080/v1/models", ip.IP)
		fmt.Println("a private (RFC 1918) address:", ip.IP.IsPrivate())
		fmt.Println("no key:  ", status(url, ""))
		if key := os.Getenv("LOCALAI_API_KEY"); key != "" {
			fmt.Println("with key:", status(url, key))
		}
		return
	}
	fmt.Println("no network address found")
}
