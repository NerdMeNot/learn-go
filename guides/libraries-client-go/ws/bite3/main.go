package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/kubernetes/scheme"
	"k8s.io/client-go/tools/clientcmd"

	"example.com/kube/standin"
)

func main() {
	srv := standin.New() // stand-in for a cluster
	defer srv.Close()
	dir, err := os.MkdirTemp("", "kube")
	if err != nil {
		log.Fatal(err)
	}
	defer os.RemoveAll(dir)
	kubeconfig, err := srv.Kubeconfig(dir)
	if err != nil {
		log.Fatal(err)
	}
	cfg, err := clientcmd.BuildConfigFromFlags("", kubeconfig)
	if err != nil {
		log.Fatal(err)
	}
	cs, err := kubernetes.NewForConfig(cfg)
	if err != nil {
		log.Fatal(err)
	}
	ctx := context.Background()

	// What the server sent, byte for byte.
	raw, err := cs.CoreV1().RESTClient().Get().AbsPath("/api/v1/namespaces/shop/pods/web-1").DoRaw(ctx)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("server sent:  %.60s...\n", raw)

	pod, err := cs.CoreV1().Pods("shop").Get(ctx, "web-1", metav1.GetOptions{})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("pod.Kind is %q and pod.APIVersion is %q\n", pod.Kind, pod.APIVersion)
	out, _ := json.Marshal(pod)
	fmt.Printf("marshalled:   %.60s...\n", out)

	// The type knows what it is, even though the value doesn't say so.
	gvks, _, err := scheme.Scheme.ObjectKinds(pod)
	if err != nil {
		log.Fatal(err)
	}
	pod.SetGroupVersionKind(gvks[0])
	out, _ = json.Marshal(pod)
	fmt.Printf("after fixing: %.60s...\n", out)
}
