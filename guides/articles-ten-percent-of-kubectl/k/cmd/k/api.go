package main

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"text/tabwriter"
	"time"

	"k/kube"
)

type API struct {
	client *http.Client
	server string
	ns     string
}

func newAPI(s settings) (*API, error) {
	cluster, err := kube.Load(s.kubeconfig)
	if err != nil {
		return nil, fmt.Errorf("reading the kubeconfig %s: %w (set --kubeconfig, or KUBECONFIG)", s.kubeconfig, err)
	}
	return &API{
		client: &http.Client{Transport: &http.Transport{
			TLSClientConfig: cluster.TLS,
			// How long the server has to start answering. Not a Client.Timeout,
			// which would also cut off a log stream that is working fine.
			ResponseHeaderTimeout: s.timeout,
		}},
		server: cluster.Server,
		ns:     s.namespace,
	}, nil
}

// orCtx reports the reason a command stopped instead of its symptom. When a context
// is cancelled, net/http fails the request in whatever way it was in the middle of
// ("use of closed network connection", say), which tells the user nothing.
func orCtx(ctx context.Context, err error) error {
	if err != nil && ctx.Err() != nil {
		return ctx.Err()
	}
	return err
}

func (a *API) get(ctx context.Context, path string, accept string) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, "GET", a.server+path, nil)
	if err != nil {
		return nil, err
	}
	if accept != "" {
		req.Header.Set("Accept", accept)
	}
	return a.client.Do(req)
}

func (a *API) podsPath() string { return "/api/v1/namespaces/" + url.PathEscape(a.ns) + "/pods" }

// apiError turns a failed response into an error, using the server's own
// explanation when it gave one.
func apiError(resp *http.Response, doing string) error {
	var status struct{ Message string }
	json.NewDecoder(resp.Body).Decode(&status) // there might not be a body
	if status.Message != "" {
		return fmt.Errorf("%s: %s", doing, status.Message)
	}
	return fmt.Errorf("%s: %s", doing, resp.Status)
}

// ---- ls ----

type Table struct {
	ColumnDefinitions []struct {
		Name     string
		Priority int
	}
	Rows []struct{ Cells []any }
}

func runLs(ctx context.Context, e env, o *options, _ []string) (err error) {
	a, err := newAPI(o.settings)
	if err != nil {
		return err
	}
	ctx, cancel := timeoutCtx(ctx, o.settings.timeout) // one deadline for the whole command
	defer cancel()
	defer func() { err = orCtx(ctx, err) }()

	resp, err := a.get(ctx, a.podsPath(), "application/json;as=Table;g=meta.k8s.io;v=v1")
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return apiError(resp, "listing pods in "+a.ns)
	}
	var table Table
	if err := json.NewDecoder(resp.Body).Decode(&table); err != nil {
		return err
	}

	var show []int // the columns kubectl shows by default
	for i, col := range table.ColumnDefinitions {
		if col.Priority == 0 {
			show = append(show, i)
		}
	}

	switch o.output {
	case "json":
		rows := []map[string]any{}
		for _, row := range table.Rows {
			obj := map[string]any{}
			for _, i := range show {
				obj[strings.ToLower(table.ColumnDefinitions[i].Name)] = row.Cells[i]
			}
			rows = append(rows, obj)
		}
		enc := json.NewEncoder(e.stdout)
		enc.SetIndent("", "  ")
		return enc.Encode(rows)
	case "", "text":
	default:
		return usagef("unknown output format %q: use text or json", o.output)
	}

	var buf strings.Builder
	w := tabwriter.NewWriter(&buf, 0, 0, 3, ' ', 0)
	var header []string
	for _, i := range show {
		header = append(header, strings.ToUpper(table.ColumnDefinitions[i].Name))
	}
	fmt.Fprintln(w, strings.Join(header, "\t"))
	for _, row := range table.Rows {
		var cells []string
		for _, i := range show {
			cells = append(cells, fmt.Sprint(row.Cells[i]))
		}
		fmt.Fprintln(w, strings.Join(cells, "\t"))
	}
	w.Flush()
	lines := strings.Split(strings.TrimRight(buf.String(), "\n"), "\n")

	if useColor(o.color, e) {
		// Colour after the table is laid out: escape codes inside the
		// cells would count as width.
		at := strings.Index(lines[0], "STATUS")
		for n, row := range table.Rows {
			for _, i := range show {
				if table.ColumnDefinitions[i].Name != "Status" {
					continue
				}
				status := fmt.Sprint(row.Cells[i])
				if status != "Running" && status != "Completed" {
					l := lines[n+1]
					lines[n+1] = l[:at] + "\x1b[31m" + status + "\x1b[0m" + l[at+len(status):]
				}
			}
		}
	}
	_, err = fmt.Fprintln(e.stdout, strings.Join(lines, "\n"))
	return err
}

// ---- restart ----

func runRestart(ctx context.Context, e env, o *options, args []string) (err error) {
	a, err := newAPI(o.settings)
	if err != nil {
		return err
	}
	ctx, cancel := timeoutCtx(ctx, o.settings.timeout)
	defer cancel()
	defer func() { err = orCtx(ctx, err) }()

	app := args[0]
	now := time.Now().Format(time.RFC3339)
	patch := fmt.Sprintf(`{"spec":{"template":{"metadata":{"annotations":{
		"kubectl.kubernetes.io/restartedAt": %q}}}}}`, now)
	path := "/apis/apps/v1/namespaces/" + url.PathEscape(a.ns) + "/deployments/" + url.PathEscape(app)
	req, err := http.NewRequestWithContext(ctx, "PATCH", a.server+path, strings.NewReader(patch))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/strategic-merge-patch+json")
	resp, err := a.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusNotFound {
		return fmt.Errorf("no deployment called %q in namespace %s (k ls -n %s shows what is there)", app, a.ns, a.ns)
	}
	if resp.StatusCode != http.StatusOK {
		return apiError(resp, "restarting "+app)
	}
	fmt.Fprintf(e.stdout, "%s restarted\n", app)
	return nil
}

// ---- logs ----

type Event struct {
	Type   string
	Object struct {
		Metadata struct{ Name string }
		Status   struct{ Phase string }
	}
}

func runLogs(ctx context.Context, e env, o *options, args []string) (err error) {
	a, err := newAPI(o.settings)
	if err != nil {
		return err
	}
	app := args[0]
	out := &syncWriter{w: e.stdout}

	if !o.follow {
		ctx, cancel := timeoutCtx(ctx, o.settings.timeout)
		defer cancel()
		defer func() { err = orCtx(ctx, err) }()
		names, err := a.podNames(ctx, app)
		if err != nil {
			return err
		}
		for _, name := range names {
			if err := a.copyLogs(ctx, out, name, false); err != nil {
				return err
			}
		}
		return nil
	}

	// Following has no deadline of its own: it ends when the user says so.
	var wg sync.WaitGroup
	defer wg.Wait()
	following := map[string]bool{} // outside the loop: it has to survive a reconnect
	for {
		err := a.watch(ctx, app, func(name string) {
			if following[name] {
				return
			}
			following[name] = true
			fmt.Fprintln(e.stderr, "following", name)
			wg.Go(func() {
				if err := a.copyLogs(ctx, out, name, true); err != nil && ctx.Err() == nil {
					fmt.Fprintf(e.stderr, "k: %s: %v\n", name, err)
				}
			})
		})
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if err != nil {
			fmt.Fprintf(e.stderr, "k: %v (trying again)\n", err)
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(time.Second):
		}
	}
}

func (a *API) podNames(ctx context.Context, app string) ([]string, error) {
	resp, err := a.get(ctx, a.podsPath()+"?labelSelector=app="+url.QueryEscape(app), "")
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, apiError(resp, "listing pods")
	}
	var list struct {
		Items []struct{ Metadata struct{ Name string } }
	}
	if err := json.NewDecoder(resp.Body).Decode(&list); err != nil {
		return nil, err
	}
	if len(list.Items) == 0 {
		return nil, fmt.Errorf("no pods with app=%s in namespace %s (k ls -n %s shows what is there)", app, a.ns, a.ns)
	}
	var names []string
	for _, it := range list.Items {
		names = append(names, it.Metadata.Name)
	}
	return names, nil
}

// copyLogs prints one pod's logs, each line starting with the end of the pod's name.
func (a *API) copyLogs(ctx context.Context, out io.Writer, name string, follow bool) error {
	resp, err := a.get(ctx, fmt.Sprintf("%s/%s/log?follow=%v", a.podsPath(), name, follow), "")
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return apiError(resp, "logs for "+name)
	}
	short := name[strings.LastIndex(name, "-")+1:] // api-7598f8cf97-bw9jt -> bw9jt
	lines := bufio.NewScanner(resp.Body)
	for lines.Scan() {
		fmt.Fprintf(out, "%s | %s\n", short, lines.Text())
	}
	return lines.Err()
}

// watch calls running for each pod it hears is running. It returns when the
// server hangs up, which it does every so often, or when ctx is cancelled.
func (a *API) watch(ctx context.Context, app string, running func(name string)) error {
	resp, err := a.get(ctx, a.podsPath()+"?watch=true&labelSelector=app="+url.QueryEscape(app), "")
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return apiError(resp, "watching pods")
	}
	events := json.NewDecoder(resp.Body)
	for {
		var ev Event
		if err := events.Decode(&ev); err == io.EOF {
			return nil // a normal hang-up
		} else if err != nil {
			return err
		}
		if ev.Object.Status.Phase == "Running" {
			running(ev.Object.Metadata.Name)
		}
	}
}

// syncWriter lets several goroutines print whole lines without mixing them up.
type syncWriter struct {
	mu sync.Mutex
	w  io.Writer
}

func (s *syncWriter) Write(p []byte) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.w.Write(p)
}
