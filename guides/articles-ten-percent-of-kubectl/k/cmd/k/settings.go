package main

import (
	"bytes"
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"text/tabwriter"
	"time"

	"go.yaml.in/yaml/v3"
)

type options struct {
	namespace, kubeconfig, timeout string
	output, color                  string
	follow                         bool
	settings                       settings
}

// A flagSpec describes one flag once. Registering it, the help and the completion
// script are all generated from it, so they can't disagree.
type flagSpec struct {
	short, long, arg, usage string
	str                     func(*options) *string
	flag                    func(*options) *bool
}

var (
	fNamespace  = flagSpec{"n", "namespace", "name", "the namespace to use (default: default)", func(o *options) *string { return &o.namespace }, nil}
	fKubeconfig = flagSpec{"", "kubeconfig", "file", "the kubeconfig to read (default: ~/.kube/config)", func(o *options) *string { return &o.kubeconfig }, nil}
	fTimeout    = flagSpec{"", "timeout", "duration", "how long to wait for the server (default: 10s)", func(o *options) *string { return &o.timeout }, nil}
	fOutput     = flagSpec{"o", "output", "text|json", "the output format (default: text)", func(o *options) *string { return &o.output }, nil}
	fColor      = flagSpec{"", "color", "auto|always|never", "when to use colour (default: auto)", func(o *options) *string { return &o.color }, nil}
	fFollow     = flagSpec{"f", "follow", "", "keep following the logs", nil, func(o *options) *bool { return &o.follow }}
)

func (s flagSpec) register(fs *flag.FlagSet, o *options) {
	names := []string{s.long}
	if s.short != "" {
		names = append(names, s.short)
	}
	for _, n := range names {
		if s.str != nil {
			fs.StringVar(s.str(o), n, "", s.usage)
		} else {
			fs.BoolVar(s.flag(o), n, false, s.usage)
		}
	}
}

func (s flagSpec) help() string {
	names := "    --" + s.long
	if s.short != "" {
		names = "-" + s.short + ", --" + s.long
	}
	if s.arg != "" {
		names += " <" + s.arg + ">"
	}
	return fmt.Sprintf("%-34s %s", names, s.usage)
}

// A setting can come from four places. The first one that has a value wins:
// a flag, then an environment variable, then the config file, then the default.
type settings struct {
	kubeconfig, namespace string
	timeout               time.Duration
	source                map[string]string // setting name -> where its value came from
	file                  string            // the config file we looked for
}

func (s settings) value(name string) string {
	switch name {
	case "kubeconfig":
		return s.kubeconfig
	case "namespace":
		return s.namespace
	default:
		return s.timeout.String()
	}
}

var settingNames = []struct{ name, env string }{
	{"kubeconfig", "KUBECONFIG"},
	{"namespace", "K_NAMESPACE"},
	{"timeout", "K_TIMEOUT"},
}

type fileConfig struct {
	Kubeconfig string `yaml:"kubeconfig"`
	Namespace  string `yaml:"namespace"`
	Timeout    string `yaml:"timeout"`
}

// configPath is where the config file lives: $XDG_CONFIG_HOME/k/config.yaml,
// which is ~/.config/k/config.yaml unless you've moved it.
func configPath(getenv func(string) string) string {
	dir := getenv("XDG_CONFIG_HOME")
	if dir == "" {
		dir = filepath.Join(getenv("HOME"), ".config")
	}
	return filepath.Join(dir, "k", "config.yaml")
}

func readConfigFile(path string) (fileConfig, error) {
	var c fileConfig
	raw, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return c, nil // no config file is fine
	} else if err != nil {
		return c, err
	}
	dec := yaml.NewDecoder(bytes.NewReader(raw))
	dec.KnownFields(true) // a typo in a key is an error, not a setting that quietly does nothing
	if err := dec.Decode(&c); err != nil && !errors.Is(err, io.EOF) {
		return c, fmt.Errorf("%s: %w", path, err)
	}
	return c, nil
}

func resolve(fs *flag.FlagSet, getenv func(string) string) (settings, error) {
	typed := map[string]string{} // the flags that were actually typed
	fs.Visit(func(f *flag.Flag) {
		name := f.Name
		if name == "n" {
			name = "namespace"
		}
		typed[name] = f.Value.String()
	})

	path := configPath(getenv)
	file, err := readConfigFile(path)
	if err != nil {
		return settings{}, usageError{err.Error()}
	}
	fromFile := map[string]string{"kubeconfig": file.Kubeconfig, "namespace": file.Namespace, "timeout": file.Timeout}
	defaults := map[string]string{
		"kubeconfig": filepath.Join(getenv("HOME"), ".kube", "config"),
		"namespace":  "default",
		"timeout":    "10s",
	}

	s := settings{source: map[string]string{}, file: path}
	values := map[string]string{}
	for _, n := range settingNames {
		switch {
		case typed[n.name] != "":
			values[n.name], s.source[n.name] = typed[n.name], "flag --"+n.name
		case getenv(n.env) != "":
			values[n.name], s.source[n.name] = getenv(n.env), "environment "+n.env
		case fromFile[n.name] != "":
			values[n.name], s.source[n.name] = fromFile[n.name], "config file"
		default:
			values[n.name], s.source[n.name] = defaults[n.name], "default"
		}
	}
	s.kubeconfig, s.namespace = values["kubeconfig"], values["namespace"]
	s.timeout, err = time.ParseDuration(values["timeout"])
	if err != nil || s.timeout <= 0 {
		return settings{}, usagef("timeout %q (from %s) is not a duration like 10s or 2m", values["timeout"], s.source["timeout"])
	}
	return s, nil
}

func runConfig(ctx context.Context, e env, o *options, args []string) error {
	s := o.settings
	w := tabwriter.NewWriter(e.stdout, 0, 0, 3, ' ', 0)
	fmt.Fprintln(w, "NAME\tVALUE\tSOURCE")
	for _, n := range settingNames {
		fmt.Fprintf(w, "%s\t%s\t%s\n", n.name, s.value(n.name), s.source[n.name])
	}
	if err := w.Flush(); err != nil {
		return err
	}
	_, err := fmt.Fprintf(e.stdout, "\nconfig file: %s\n", s.file)
	return err
}
