package main

import (
	"context"
	"fmt"
	"sort"
	"time"

	"example.com/milvus/fake"
	"github.com/milvus-io/milvus-proto/go-api/v3/milvuspb"
	"github.com/milvus-io/milvus/client/v3/milvusclient"
)

func main() {
	srv, addr, stop := fake.Start()
	defer stop()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// A client left on its defaults, and one that opted out.
	defaults := &milvusclient.ClientConfig{Address: addr}
	optedOut := &milvusclient.ClientConfig{Address: addr, TelemetryConfig: &milvusclient.TelemetryConfig{Enabled: false}}

	cli, err := milvusclient.New(ctx, defaults)
	if err != nil {
		panic(err)
	}
	srv.WaitFor("ClientHeartbeat")
	cli.Close(ctx)
	fmt.Println("default config, heartbeats received:", len(srv.Requests("ClientHeartbeat")))

	cli, err = milvusclient.New(ctx, optedOut)
	if err != nil {
		panic(err)
	}
	time.Sleep(500 * time.Millisecond)
	cli.Close(ctx)
	fmt.Println("Enabled: false, heartbeats received in total:", len(srv.Requests("ClientHeartbeat")))

	req := srv.Requests("ClientHeartbeat")[0].(*milvuspb.ClientHeartbeatRequest)
	info := req.GetClientInfo()
	fmt.Println()
	fmt.Println("first heartbeat carried:")
	fmt.Println("  sdk_type    =", info.GetSdkType())
	fmt.Println("  sdk_version =", info.GetSdkVersion())
	fmt.Println("  host set    =", info.GetHost() != "")
	var keys []string
	for k := range info.GetReserved() {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	fmt.Println("  reserved    =", keys)
	fmt.Println("  metrics     =", len(req.GetMetrics()), "operations")
}
