// k, attempt 2: let the API server draw the table.
package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"
	"text/tabwriter"
	"time"

	"k/kube"
)

type Table struct {
	ColumnDefinitions []struct {
		Name     string
		Priority int
	}
	Rows []struct{ Cells []any }
}

func main() {
	log.SetFlags(0)
	cluster, err := kube.Load("")
	if err != nil {
		log.Fatal(err)
	}
	client := &http.Client{
		Timeout:   10 * time.Second,
		Transport: &http.Transport{TLSClientConfig: cluster.TLS},
	}
	if err := ls(client, cluster.Server); err != nil {
		log.Fatal(err)
	}
}

func ls(client *http.Client, server string) error {
	req, err := http.NewRequest("GET", server+"/api/v1/namespaces/default/pods", nil)
	if err != nil {
		return err
	}
	req.Header.Set("Accept", "application/json;as=Table;g=meta.k8s.io;v=v1")
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("listing pods: %s", resp.Status)
	}

	var table Table
	if err := json.NewDecoder(resp.Body).Decode(&table); err != nil {
		return err
	}

	w := tabwriter.NewWriter(os.Stdout, 0, 0, 3, ' ', 0)
	// Priority 0 columns are the ones kubectl shows without -o wide.
	var show []int
	for i, col := range table.ColumnDefinitions {
		if col.Priority == 0 {
			show = append(show, i)
			fmt.Fprintf(w, "%s\t", strings.ToUpper(col.Name))
		}
	}
	fmt.Fprintln(w)
	for _, row := range table.Rows {
		for _, i := range show {
			fmt.Fprintf(w, "%v\t", row.Cells[i])
		}
		fmt.Fprintln(w)
	}
	return w.Flush()
}
