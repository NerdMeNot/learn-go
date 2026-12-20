// Read a product from JSON with sonic, then write it back three ways.
package main

import (
	"encoding/json"
	"fmt"

	"github.com/bytedance/sonic"
)

type Product struct {
	Name  string         `json:"name"`
	Stock map[string]int `json:"stock"`
}

func main() {
	body := []byte(`{"name": "Salt & vinegar crisps", "stock": {"leeds": 4, "cork": 12, "porto": 7}}`)

	var p Product
	if err := sonic.Unmarshal(body, &p); err != nil {
		panic(err)
	}
	fmt.Printf("decoded: %s, %d in Cork\n\n", p.Name, p.Stock["cork"])

	std, _ := json.Marshal(p)
	compat, _ := sonic.ConfigStd.Marshal(p)
	fast, _ := sonic.Marshal(p)

	fmt.Printf("encoding/json    %s\n", std)
	fmt.Printf("sonic.ConfigStd  %s\n", compat)
	fmt.Printf("sonic.Marshal    %s\n", fast)
}
