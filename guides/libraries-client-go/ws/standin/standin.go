// Package standin is a very small pretend Kubernetes API server. It serves
// three pods in the namespace "shop" and answers everything else with the
// same 404 body a real API server sends. There is no cluster in the runner,
// so every program on this page talks to this instead.
package standin

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/labels"
)

// Server is the stand-in. Requests records "METHOD path?query" for each call.
type Server struct {
	*httptest.Server
	mu       sync.Mutex
	requests []string
}

// Requests returns a copy of what the server has been asked so far.
func (s *Server) Requests() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]string(nil), s.requests...)
}

func pod(name, app, phase string) corev1.Pod {
	return corev1.Pod{
		TypeMeta: metav1.TypeMeta{Kind: "Pod", APIVersion: "v1"},
		ObjectMeta: metav1.ObjectMeta{
			Name:      name,
			Namespace: "shop",
			Labels:    map[string]string{"app": app},
		},
		Status: corev1.PodStatus{Phase: corev1.PodPhase(phase)},
	}
}

// New starts the stand-in. Close it when you're done.
func New() *Server {
	pods := []corev1.Pod{
		pod("web-1", "web", "Running"),
		pod("web-2", "web", "Pending"),
		pod("db-1", "db", "Running"),
	}
	s := &Server{}
	s.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		s.mu.Lock()
		s.requests = append(s.requests, r.Method+" "+r.URL.RequestURI())
		s.mu.Unlock()

		w.Header().Set("Content-Type", "application/json")
		const prefix = "/api/v1/namespaces/shop/pods"
		switch {
		case r.URL.Path == prefix:
			sel, err := labels.Parse(r.URL.Query().Get("labelSelector"))
			if err != nil {
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}
			list := corev1.PodList{TypeMeta: metav1.TypeMeta{Kind: "PodList", APIVersion: "v1"}}
			for _, p := range pods {
				if sel.Matches(labels.Set(p.Labels)) {
					list.Items = append(list.Items, p)
				}
			}
			json.NewEncoder(w).Encode(list)
		case strings.HasPrefix(r.URL.Path, prefix+"/"):
			name := strings.TrimPrefix(r.URL.Path, prefix+"/")
			for _, p := range pods {
				if p.Name == name {
					json.NewEncoder(w).Encode(p)
					return
				}
			}
			notFound(w, `pods "`+name+`" not found`)
		default:
			notFound(w, "the server could not find the requested resource")
		}
	}))
	return s
}

func notFound(w http.ResponseWriter, msg string) {
	w.WriteHeader(http.StatusNotFound)
	json.NewEncoder(w).Encode(metav1.Status{
		TypeMeta: metav1.TypeMeta{Kind: "Status", APIVersion: "v1"},
		Status:   metav1.StatusFailure,
		Message:  msg,
		Reason:   metav1.StatusReasonNotFound,
		Code:     http.StatusNotFound,
	})
}

// Kubeconfig writes a kubeconfig file that points at the server, as `kubectl`
// would find one in ~/.kube/config, and returns its path.
func (s *Server) Kubeconfig(dir string) (string, error) {
	path := filepath.Join(dir, "config")
	body := `apiVersion: v1
kind: Config
clusters:
- name: stand-in
  cluster:
    server: ` + s.URL + `
contexts:
- name: dev
  context:
    cluster: stand-in
    namespace: shop
current-context: dev
`
	return path, os.WriteFile(path, []byte(body), 0o600)
}
