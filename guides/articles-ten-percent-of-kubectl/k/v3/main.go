// k, attempt 3: subcommands, by hand.
package main

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strings"
	"text/tabwriter"
	"time"

	"k/kube"
)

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

	switch os.Args[1] {
	case "ls":
		err = ls(client, cluster.Server)
	case "logs":
		follow := os.Args[2] == "-f"
		app := os.Args[len(os.Args)-1]
		err = logs(client, cluster.Server, app, follow)
	case "restart":
		err = restart(client, cluster.Server, os.Args[2])
	}
	if err != nil {
		log.Fatal(err)
	}
}

type Table struct {
	ColumnDefinitions []struct {
		Name     string
		Priority int
	}
	Rows []struct{ Cells []any }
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

func logs(client *http.Client, server, app string, follow bool) error {
	pods := server + "/api/v1/namespaces/default/pods"

	// 1. Which pods are labelled app=<app>?
	resp, err := client.Get(pods + "?labelSelector=app=" + app)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	var list struct {
		Items []struct{ Metadata struct{ Name string } }
	}
	if err := json.NewDecoder(resp.Body).Decode(&list); err != nil {
		return err
	}
	if len(list.Items) == 0 {
		return fmt.Errorf("no pods with app=%s", app)
	}
	name := list.Items[0].Metadata.Name
	fmt.Println("following", name)

	// 2. Give me that one's logs. With follow=true, don't stop.
	stream, err := client.Get(fmt.Sprintf("%s/%s/log?follow=%v", pods, name, follow))
	if err != nil {
		return err
	}
	defer stream.Body.Close()
	if stream.StatusCode != http.StatusOK {
		return fmt.Errorf("logs for %s: %s", name, stream.Status)
	}
	_, err = io.Copy(os.Stdout, stream.Body)
	return err
}

func restart(client *http.Client, server, app string) error {
	now := time.Now().Format(time.RFC3339)
	patch := fmt.Sprintf(`{"spec":{"template":{"metadata":{"annotations":{
		"kubectl.kubernetes.io/restartedAt": %q}}}}}`, now)

	url := server + "/apis/apps/v1/namespaces/default/deployments/" + app
	req, err := http.NewRequest("PATCH", url, strings.NewReader(patch))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/strategic-merge-patch+json")
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("restarting %s: %s", app, resp.Status)
	}
	fmt.Printf("%s restarted\n", app)
	return nil
}
