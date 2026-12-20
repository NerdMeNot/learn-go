package main

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"runtime"

	"cloud.google.com/go/storage"
)

func main() {
	// A stand-in for Cloud Storage that accepts every upload.
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"name":"hello.txt","bucket":"receipts"}`)
	}))
	defer srv.Close()
	os.Setenv("STORAGE_EMULATOR_HOST", srv.URL)

	ctx := context.Background()
	client, err := storage.NewClient(ctx)
	if err != nil {
		fmt.Println("NewClient:", err)
		return
	}
	defer client.Close()

	upload := func(configure func(*storage.Writer)) float64 {
		var before, after runtime.MemStats
		runtime.ReadMemStats(&before)
		w := client.Bucket("receipts").Object("hello.txt").NewWriter(ctx)
		configure(w)
		w.Write([]byte("hello, bucket\n"))
		if err := w.Close(); err != nil {
			fmt.Println("Close:", err)
		}
		runtime.ReadMemStats(&after)
		return float64(after.TotalAlloc-before.TotalAlloc) / (1 << 20)
	}

	small := func(w *storage.Writer) { w.ChunkSize = 256 * 1024 }
	keep := func(w *storage.Writer) {}

	upload(small) // warm up, so one-off setup is not counted
	fmt.Printf("14 bytes, default ChunkSize: %.0f MiB allocated\n", upload(keep))
	fmt.Printf("14 bytes, ChunkSize 256 KiB: %.1f MiB allocated\n", upload(small))
}
