package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/rest"
	"k8s.io/client-go/tools/clientcmd"

	"example.com/kube/standin"
)

// getUntilItFails asks for web-1 again and again, for at most two seconds.
func getUntilItFails(cfg *rest.Config) (int, error) {
	cs, err := kubernetes.NewForConfig(cfg)
	if err != nil {
		log.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	for n := 0; n < 100; n++ {
		if _, err := cs.CoreV1().Pods("shop").Get(ctx, "web-1", metav1.GetOptions{}); err != nil {
			return n, err
		}
	}
	return 100, nil
}

func main() {
	srv := standin.New() // stand-in for a cluster; it answers at once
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

	fmt.Printf("QPS and Burst in the config: %v and %v\n", cfg.QPS, cfg.Burst)
	n, err := getUntilItFails(cfg)
	fmt.Printf("defaults: %d Gets worked, then: %v\n", n, err)

	cfg.QPS, cfg.Burst = 100, 200
	n, err = getUntilItFails(cfg)
	fmt.Printf("QPS 100, Burst 200: %d Gets worked, error: %v\n", n, err)

	fmt.Println("requests the server received in total:", len(srv.Requests()))
}
