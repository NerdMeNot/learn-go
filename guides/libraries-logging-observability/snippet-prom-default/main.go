// promhttp.Handler() serves the default registry, which comes with Go runtime and process
// metrics. And registering the same metric twice panics.
package main

import (
	"bufio"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sort"
	"strings"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

func main() {
	srv := httptest.NewServer(promhttp.Handler())
	defer srv.Close()
	res, err := http.Get(srv.URL)
	if err != nil {
		panic(err)
	}
	prefixes := map[string]int{}
	sc := bufio.NewScanner(res.Body)
	for sc.Scan() {
		if name, ok := strings.CutPrefix(sc.Text(), "# TYPE "); ok {
			prefix, _, _ := strings.Cut(name, "_")
			prefixes[prefix]++
		}
	}
	res.Body.Close()
	var names []string
	for p, n := range prefixes {
		names = append(names, fmt.Sprintf("%s_*: %d", p, n))
	}
	sort.Strings(names)
	fmt.Println("metric families in the default registry:", strings.Join(names, ", "))

	// The second registration of the same name and labels panics.
	for range 2 {
		prometheus.MustRegister(prometheus.NewCounter(prometheus.CounterOpts{
			Name: "books_http_requests_total", Help: "HTTP requests served.",
		}))
	}
}
