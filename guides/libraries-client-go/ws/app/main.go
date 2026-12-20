package main

import (
	"context"
	"fmt"
	"log"
	"os"

	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/tools/clientcmd"

	"example.com/kube/standin"
)

func main() {
	// Stand-in: there is no cluster here, so this is a tiny fake API server.
	srv := standin.New()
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

	// From here on it's what you'd write against a real cluster: read a
	// kubeconfig, build a clientset, call the API.
	cfg, err := clientcmd.BuildConfigFromFlags("", kubeconfig)
	if err != nil {
		log.Fatal(err)
	}
	cs, err := kubernetes.NewForConfig(cfg)
	if err != nil {
		log.Fatal(err)
	}

	ctx := context.Background()
	pods, err := cs.CoreV1().Pods("shop").List(ctx, metav1.ListOptions{LabelSelector: "app=web"})
	if err != nil {
		log.Fatal(err)
	}
	for _, p := range pods.Items {
		fmt.Printf("%s is %s\n", p.Name, p.Status.Phase)
	}

	_, err = cs.CoreV1().Pods("shop").Get(ctx, "cache-1", metav1.GetOptions{})
	fmt.Println("error:", err)
	fmt.Println("IsNotFound:", apierrors.IsNotFound(err))

	fmt.Println()
	for _, r := range srv.Requests() {
		fmt.Println("the server saw:", r)
	}
}
