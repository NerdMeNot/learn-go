package main

import (
	"fmt"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
)

func handler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "partial report")
	// Too late: the status line and headers went out with the first write.
	w.Header().Set("X-Report-Status", "failed")
	w.WriteHeader(http.StatusInternalServerError)
}

func main() {
	srv := httptest.NewUnstartedServer(http.HandlerFunc(handler))
	srv.Config.ErrorLog = log.New(os.Stdout, "server log: ", 0) // the server's own log, shown here
	srv.Start()
	defer srv.Close()

	resp, err := http.Get(srv.URL)
	if err != nil {
		fmt.Println(err)
		return
	}
	body, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	fmt.Printf("status: %d, X-Report-Status: %q, body: %q\n",
		resp.StatusCode, resp.Header.Get("X-Report-Status"), body)
}
