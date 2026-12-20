package main

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"time"
)

func main() {
	slow := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(2 * time.Second) // imagine this never ended
		fmt.Fprint(w, "finally")
	}))
	defer slow.Close()

	client := &http.Client{Timeout: 300 * time.Millisecond}
	_, err := client.Get(slow.URL)
	fmt.Println("our client:", errors.Unwrap(err))

	fmt.Println("default Timeout:", http.DefaultClient.Timeout)
	resp, err := http.Get(slow.URL)
	if err != nil {
		fmt.Println(err)
		return
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	fmt.Println("default client waited and got:", string(body))
}
