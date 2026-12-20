// k, attempt 1: list the pods.
package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"

	"k/kube"
)

type PodList struct {
	Items []struct {
		Metadata struct{ Name string }
		Status   struct{ Phase string }
	}
}

func main() {
	log.SetFlags(0)
	cluster, err := kube.Load("")
	if err != nil {
		log.Fatal(err)
	}
	client := &http.Client{
		Timeout:   10 * time.Second, // we are responsible adults
		Transport: &http.Transport{TLSClientConfig: cluster.TLS},
	}

	resp, err := client.Get(cluster.Server + "/api/v1/namespaces/default/pods")
	if err != nil {
		log.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		log.Fatal(resp.Status)
	}

	var pods PodList
	if err := json.NewDecoder(resp.Body).Decode(&pods); err != nil {
		log.Fatal(err)
	}
	for _, p := range pods.Items {
		fmt.Printf("%-25s %s\n", p.Metadata.Name, p.Status.Phase)
	}
}
