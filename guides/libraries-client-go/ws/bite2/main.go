package main

import (
	"context"
	"fmt"
	"log"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/labels"
	"k8s.io/client-go/informers"
	"k8s.io/client-go/kubernetes/fake"
)

func main() {
	// Stand-in: a fake clientset that keeps its pods in memory.
	web := &corev1.Pod{ObjectMeta: metav1.ObjectMeta{
		Name: "web-1", Namespace: "shop", Labels: map[string]string{"env": "prod"},
	}}
	cs := fake.NewClientset(web)

	factory := informers.NewSharedInformerFactory(cs, 0)
	podInformer := factory.Core().V1().Pods()
	lister := podInformer.Lister()
	podInformer.Informer() // asking for the informer is what registers it
	stop := make(chan struct{})
	defer close(stop)
	factory.Start(stop)
	factory.WaitForCacheSync(stop)

	prod := labels.SelectorFromSet(labels.Set{"env": "prod"})
	show := func(when string) {
		cached, _ := lister.Pods("shop").List(prod)
		fromAPI, err := cs.CoreV1().Pods("shop").Get(context.Background(), "web-1", metav1.GetOptions{})
		if err != nil {
			log.Fatal(err)
		}
		fmt.Printf("%-24s cache has %d prod pods; the API says web-1 is env=%s\n",
			when, len(cached), fromAPI.Labels["env"])
	}
	show("to start with:")

	// Take it out of the cache, change a label "just for this function".
	p, err := lister.Pods("shop").Get("web-1")
	if err != nil {
		log.Fatal(err)
	}
	p.Labels["env"] = "staging"
	show("after changing p.Labels:")

	// Put it back, the right way round: change a copy.
	p.Labels["env"] = "prod"
	c := p.DeepCopy()
	c.Labels["env"] = "staging"
	show("after changing a copy:")
}
