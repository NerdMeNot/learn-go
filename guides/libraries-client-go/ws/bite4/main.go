package main

import (
	"context"
	"fmt"
	"log"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes/fake"
)

func pod(name, app string, phase corev1.PodPhase) *corev1.Pod {
	return &corev1.Pod{
		ObjectMeta: metav1.ObjectMeta{Name: name, Namespace: "shop", Labels: map[string]string{"app": app}},
		Status:     corev1.PodStatus{Phase: phase},
	}
}

func names(l *corev1.PodList) []string {
	var out []string
	for _, p := range l.Items {
		out = append(out, p.Name)
	}
	return out
}

func main() {
	// Stand-in: the fake clientset that client-go ships for tests.
	cs := fake.NewClientset(
		pod("web-1", "web", corev1.PodRunning),
		pod("web-2", "web", corev1.PodPending),
		pod("db-1", "db", corev1.PodRunning),
	)
	ctx := context.Background()
	pods := cs.CoreV1().Pods("shop")

	byLabel, err := pods.List(ctx, metav1.ListOptions{LabelSelector: "app=web"})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("app=web:               ", names(byLabel))

	byField, err := pods.List(ctx, metav1.ListOptions{FieldSelector: "status.phase=Running"})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("status.phase=Running:  ", names(byField))

	// A real API server picks the name when you give it a prefix.
	made, err := pods.Create(ctx, &corev1.Pod{ObjectMeta: metav1.ObjectMeta{GenerateName: "job-"}}, metav1.CreateOptions{})
	fmt.Printf("GenerateName job-:      name=%q err=%v\n", made.Name, err)
}
