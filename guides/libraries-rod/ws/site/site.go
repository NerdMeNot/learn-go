// Package site is the little shop every program on the Rod page visits. The list of
// products is not in the HTML: a script adds it half a second after the page loads.
package site

import (
	"fmt"
	"net/http"
	"net/http/httptest"
)

const page = `<!doctype html>
<title>Gopher Shop</title>
<input id="q" placeholder="search"> <button id="go">Search</button>
<ul id="list"></ul>
<script>
  const products = [
    {name: "Gopher plush", price: 12},
    {name: "Gopher mug", price: 9},
    {name: "Gopher stickers", price: 3},
  ];
  function show(filter) {
    document.getElementById("list").innerHTML = products
      .filter(p => p.name.toLowerCase().includes(filter))
      .map(p => '<li class="item"><span class="name">' + p.name + '</span> $<span class="price">' + p.price + '</span></li>')
      .join("");
  }
  setTimeout(() => show(""), 500);
  document.getElementById("go").onclick = () => show(document.getElementById("q").value.toLowerCase());
</script>
`

// New starts the shop on a random local port. Close it when you are done.
func New() *httptest.Server {
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, page)
	}))
}
