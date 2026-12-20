// Command bite2 looks up a key that has dots in its name.
package main

import (
	"fmt"

	"github.com/tidwall/gjson"
)

func main() {
	pod := `{"labels":{"app.kubernetes.io/name":"checkout"}}`
	key := "app.kubernetes.io/name"

	plain := gjson.Get(pod, "labels."+key)
	fmt.Printf("glued on: %q, exists: %t\n", plain.String(), plain.Exists())

	escaped := gjson.Get(pod, "labels."+gjson.Escape(key))
	fmt.Printf("escaped:  %q, exists: %t\n", escaped.String(), escaped.Exists())

	fmt.Println("the path: ", "labels."+gjson.Escape(key))
}
