// k, attempt 8: when the server hangs up, ask again.
package main

import (
	"bufio"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"sync"
	"text/tabwriter"
	"time"

	"k/kube"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

// run is the whole program. It gets its arguments and its output streams as
// parameters and returns the exit code, so a test can call it like any function.
func run(args []string, stdout, stderr io.Writer) int {
	err := dispatch(args, stdout, stderr)
	var usage usageError
	switch {
	case err == nil:
		return 0
	case errors.As(err, &usage):
		fmt.Fprintf(stderr, "k: %v\nusage: %s\n", usage.msg, usage.usage)
		return 2
	default:
		fmt.Fprintln(stderr, "k:", err)
		return 1
	}
}

// A usageError means the user typed the command wrong, which is not
// the same thing as the command failing. Scripts can tell the two apart.
type usageError struct{ msg, usage string }

func (e usageError) Error() string { return e.msg }

func dispatch(args []string, stdout, stderr io.Writer) error {
	const top = "k ls [-o text|json] | k logs [-f] <app> | k restart <app>"
	if len(args) == 0 {
		return usageError{"missing command", top}
	}
	cmd, rest := args[0], args[1:]
	if cmd == "-h" || cmd == "--help" || cmd == "help" {
		fmt.Fprintln(stdout, "usage:", top)
		return nil
	}

	// Each subcommand has its own flags, and says how many arguments it takes.
	fs := flag.NewFlagSet(cmd, flag.ContinueOnError)
	fs.SetOutput(io.Discard) // we print our own errors, once
	var (
		output, colour string
		follow         bool
		needs          int
	)
	switch cmd {
	case "ls":
		fs.StringVar(&output, "o", "text", "")
		fs.StringVar(&output, "output", "text", "")
		fs.StringVar(&colour, "color", "auto", "")
	case "logs":
		fs.BoolVar(&follow, "f", false, "")
		fs.BoolVar(&follow, "follow", false, "")
		needs = 1
	case "restart":
		needs = 1
	default:
		return usageError{fmt.Sprintf("unknown command %q", cmd), top}
	}
	if err := fs.Parse(rest); errors.Is(err, flag.ErrHelp) {
		fmt.Fprintln(stdout, "usage:", top)
		return nil
	} else if err != nil {
		return usageError{err.Error(), top}
	}
	rest = fs.Args()
	if len(rest) != needs {
		msg := fmt.Sprintf("%s takes %d argument(s), got %d", cmd, needs, len(rest))
		for _, a := range rest {
			if strings.HasPrefix(a, "-") {
				msg = fmt.Sprintf("flag %s has to come before the app name", a)
			}
		}
		return usageError{msg, top}
	}

	cluster, err := kube.Load("")
	if err != nil {
		return err
	}
	client := &http.Client{Transport: &http.Transport{
		TLSClientConfig:       cluster.TLS,
		ResponseHeaderTimeout: 10 * time.Second,
	}}
	api := &API{client: client, server: cluster.Server, ns: "default"}

	switch cmd {
	case "ls":
		return api.ls(stdout, output, useColor(colour, stdout))
	case "logs":
		return api.logs(stdout, stderr, rest[0], follow)
	default:
		return api.restart(stdout, rest[0])
	}
}

// useColor decides whether to colour the output: only when we were asked to,
// or when auto and a person is probably looking at a terminal.
func useColor(mode string, out io.Writer) bool {
	switch mode {
	case "always":
		return true
	case "never":
		return false
	}
	if os.Getenv("NO_COLOR") != "" || os.Getenv("TERM") == "dumb" {
		return false
	}
	f, ok := out.(*os.File)
	if !ok {
		return false
	}
	info, err := f.Stat()
	return err == nil && info.Mode()&os.ModeCharDevice != 0
}

type API struct {
	client *http.Client
	server string
	ns     string
}

type Table struct {
	ColumnDefinitions []struct {
		Name     string
		Priority int
	}
	Rows []struct{ Cells []any }
}

func (a *API) ls(stdout io.Writer, format string, colour bool) error {
	req, err := http.NewRequest("GET", a.server+"/api/v1/namespaces/"+a.ns+"/pods", nil)
	if err != nil {
		return err
	}
	req.Header.Set("Accept", "application/json;as=Table;g=meta.k8s.io;v=v1")
	resp, err := a.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return apiError(resp, "listing pods")
	}
	var table Table
	if err := json.NewDecoder(resp.Body).Decode(&table); err != nil {
		return err
	}

	// The columns kubectl shows by default.
	var show []int
	for i, col := range table.ColumnDefinitions {
		if col.Priority == 0 {
			show = append(show, i)
		}
	}

	if format == "json" {
		var rows []map[string]any
		for _, row := range table.Rows {
			obj := map[string]any{}
			for _, i := range show {
				obj[strings.ToLower(table.ColumnDefinitions[i].Name)] = row.Cells[i]
			}
			rows = append(rows, obj)
		}
		enc := json.NewEncoder(stdout)
		enc.SetIndent("", "  ")
		return enc.Encode(rows)
	}
	if format != "text" {
		return usageError{fmt.Sprintf("unknown output format %q", format), "k ls -o text|json"}
	}

	var buf strings.Builder
	w := tabwriter.NewWriter(&buf, 0, 0, 3, ' ', 0)
	statusCol := -1
	var header []string
	for n, i := range show {
		name := table.ColumnDefinitions[i].Name
		if name == "Status" {
			statusCol = n
		}
		header = append(header, strings.ToUpper(name))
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
	if colour && statusCol >= 0 {
		// Colour after the table is laid out: the escape codes would
		// count as width if they were inside the cells.
		at := strings.Index(lines[0], "STATUS")
		for n, row := range table.Rows {
			status := fmt.Sprint(row.Cells[show[statusCol]])
			if status != "Running" && status != "Completed" {
				l := lines[n+1]
				lines[n+1] = l[:at] + "\x1b[31m" + status + "\x1b[0m" + l[at+len(status):]
			}
		}
	}
	_, err = fmt.Fprintln(stdout, strings.Join(lines, "\n"))
	return err
}

type Event struct {
	Type   string
	Object struct {
		Metadata struct{ Name string }
		Status   struct{ Phase string }
	}
}

func (a *API) logs(stdout, stderr io.Writer, app string, follow bool) error {
	if !follow {
		return a.logsOnce(stdout, stderr, app)
	}
	var wg sync.WaitGroup
	following := map[string]bool{} // outside the loop: it has to survive a reconnect
	for {
		err := a.watch(app, func(name string) {
			if following[name] {
				return
			}
			following[name] = true
			wg.Go(func() { a.follow(stdout, stderr, name) })
		})
		if err != nil {
			fmt.Fprintf(stderr, "k: %v (trying again)\n", err)
		}
		time.Sleep(time.Second)
	}
}

// watch calls running for every pod it hears is running, until the server hangs up.
func (a *API) watch(app string, running func(name string)) error {
	resp, err := a.client.Get(a.server + "/api/v1/namespaces/" + a.ns + "/pods?watch=true&labelSelector=app=" + app)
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

func (a *API) logsOnce(stdout, stderr io.Writer, app string) error {
	pods := a.server + "/api/v1/namespaces/" + a.ns + "/pods"

	resp, err := a.client.Get(pods + "?labelSelector=app=" + app)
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
		return fmt.Errorf("no pods with app=%s in namespace %s", app, a.ns)
	}
	name := list.Items[0].Metadata.Name

	stream, err := a.client.Get(fmt.Sprintf("%s/%s/log", pods, name))
	if err != nil {
		return err
	}
	defer stream.Body.Close()
	if stream.StatusCode != http.StatusOK {
		return apiError(stream, "logs for "+name)
	}
	if _, err := io.Copy(stdout, stream.Body); err != nil {
		return err
	}
	return nil
}

// follow prints one pod's logs, a line at a time, until the pod's stream ends.
func (a *API) follow(stdout, stderr io.Writer, name string) {
	short := name[strings.LastIndex(name, "-")+1:] // api-7598f8cf97-bw9jt -> bw9jt

	resp, err := a.client.Get(a.server + "/api/v1/namespaces/" + a.ns + "/pods/" + name + "/log?follow=true")
	if err != nil {
		fmt.Fprintf(stderr, "%s | %v\n", short, err)
		return
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		var problem struct{ Message string }
		json.NewDecoder(resp.Body).Decode(&problem) // there might not be a body at all
		fmt.Fprintf(stderr, "%s | %s\n", short, strings.TrimSpace(resp.Status+"  "+problem.Message))
		return
	}
	lines := bufio.NewScanner(resp.Body)
	for lines.Scan() {
		fmt.Fprintf(stdout, "%s | %s\n", short, lines.Text())
	}
}

func (a *API) restart(stdout io.Writer, app string) error {
	now := time.Now().Format(time.RFC3339)
	patch := fmt.Sprintf(`{"spec":{"template":{"metadata":{"annotations":{
		"kubectl.kubernetes.io/restartedAt": %q}}}}}`, now)

	url := a.server + "/apis/apps/v1/namespaces/" + a.ns + "/deployments/" + app
	req, err := http.NewRequest("PATCH", url, strings.NewReader(patch))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/strategic-merge-patch+json")
	resp, err := a.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return apiError(resp, "restarting "+app)
	}
	fmt.Fprintf(stdout, "%s restarted\n", app)
	return nil
}

// apiError turns a failed response into an error, using the server's own explanation
// when it gave one.
func apiError(resp *http.Response, doing string) error {
	var status struct{ Message string }
	json.NewDecoder(resp.Body).Decode(&status) // there might not be a body
	if status.Message != "" {
		return fmt.Errorf("%s: %s", doing, status.Message)
	}
	return fmt.Errorf("%s: %s", doing, resp.Status)
}
