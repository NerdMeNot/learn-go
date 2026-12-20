// Package kube reads the three things we need out of ~/.kube/config:
// where the API server is, how to recognise it, and how to prove who we are.
package kube

import (
	"crypto/tls"
	"crypto/x509"
	"encoding/base64"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"go.yaml.in/yaml/v3"
)

type Cluster struct {
	Server string      // where to send requests
	TLS    *tls.Config // who to trust, and who we are
}

type kubeconfig struct {
	CurrentContext string `yaml:"current-context"`
	Contexts       []struct {
		Name    string
		Context struct{ Cluster, User string }
	}
	Clusters []struct {
		Name    string
		Cluster struct {
			Server string
			CA     string `yaml:"certificate-authority-data"`
		}
	}
	Users []struct {
		Name string
		User struct {
			Cert string `yaml:"client-certificate-data"`
			Key  string `yaml:"client-key-data"`
		}
	}
}

// DefaultPath is where kubectl looks when nobody says otherwise.
func DefaultPath() string {
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".kube", "config")
}

// Load reads the current context of the kubeconfig at path.
func Load(path string) (Cluster, error) {
	if path == "" {
		path = DefaultPath()
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return Cluster{}, err
	}
	var file kubeconfig
	if err := yaml.Unmarshal(raw, &file); err != nil {
		return Cluster{}, fmt.Errorf("reading %s: %w", path, err)
	}

	// A context is just a pair of names: this cluster, as this user.
	var clusterName, userName string
	for _, c := range file.Contexts {
		if c.Name == file.CurrentContext {
			clusterName, userName = c.Context.Cluster, c.Context.User
		}
	}
	out := Cluster{TLS: &tls.Config{}}
	for _, c := range file.Clusters {
		if c.Name != clusterName {
			continue
		}
		out.Server = c.Cluster.Server
		ca, err := base64.StdEncoding.DecodeString(c.Cluster.CA)
		if err != nil {
			return Cluster{}, fmt.Errorf("decoding the CA: %w", err)
		}
		out.TLS.RootCAs = x509.NewCertPool()
		if !out.TLS.RootCAs.AppendCertsFromPEM(ca) {
			return Cluster{}, errors.New("no certificate-authority-data for the current cluster")
		}
	}
	for _, u := range file.Users {
		if u.Name != userName {
			continue
		}
		if u.User.Cert == "" && u.User.Key == "" {
			continue // no client certificate: the server will say if that's a problem
		}
		cert, err := base64.StdEncoding.DecodeString(u.User.Cert)
		if err != nil {
			return Cluster{}, fmt.Errorf("decoding the client certificate: %w", err)
		}
		key, err := base64.StdEncoding.DecodeString(u.User.Key)
		if err != nil {
			return Cluster{}, fmt.Errorf("decoding the client key: %w", err)
		}
		pair, err := tls.X509KeyPair(cert, key)
		if err != nil {
			return Cluster{}, fmt.Errorf("reading the client certificate: %w", err)
		}
		out.TLS.Certificates = []tls.Certificate{pair}
	}
	if out.Server == "" {
		return Cluster{}, fmt.Errorf("no cluster for context %q in %s", file.CurrentContext, path)
	}
	return out, nil
}
