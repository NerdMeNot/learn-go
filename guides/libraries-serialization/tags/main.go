// A struct with json tags only, encoded by each library on the page:
// which name does each one give the field?
package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"sort"
	"strings"

	"github.com/BurntSushi/toml"
	"github.com/fxamacker/cbor/v2"
	"github.com/vmihailenco/msgpack/v5"
	"go.yaml.in/yaml/v4"

	gotoml "github.com/pelletier/go-toml/v2"
)

// Customer has a json tag and no other.
type Customer struct {
	FullName string `json:"full_name"`
	VIP      bool   `json:"vip,omitempty"`
}

var c = Customer{FullName: "Ada Lovelace"}

func main() {
	show("encoding/json", keysJSON(must(json.Marshal(c))))
	show("yaml/v4", keysYAML(must(yaml.Marshal(c))))

	var buf bytes.Buffer
	if err := toml.NewEncoder(&buf).Encode(c); err != nil {
		panic(err)
	}
	show("BurntSushi/toml", keysTOML(buf.Bytes()))
	show("go-toml/v2", keysTOML(must(gotoml.Marshal(c))))

	var mp map[string]any
	if err := msgpack.Unmarshal(must(msgpack.Marshal(c)), &mp); err != nil {
		panic(err)
	}
	show("msgpack/v5", keysOf(mp))

	var cb map[string]any
	if err := cbor.Unmarshal(must(cbor.Marshal(c)), &cb); err != nil {
		panic(err)
	}
	show("cbor/v2", keysOf(cb))
}

func show(lib string, keys []string) { fmt.Printf("%-16s %s\n", lib, strings.Join(keys, ", ")) }

func keysJSON(b []byte) []string {
	var m map[string]any
	if err := json.Unmarshal(b, &m); err != nil {
		panic(err)
	}
	return keysOf(m)
}

func keysYAML(b []byte) []string {
	var m map[string]any
	if err := yaml.Unmarshal(b, &m); err != nil {
		panic(err)
	}
	return keysOf(m)
}

func keysTOML(b []byte) []string {
	var m map[string]any
	if err := gotoml.Unmarshal(b, &m); err != nil {
		panic(err)
	}
	return keysOf(m)
}

func keysOf(m map[string]any) []string {
	var ks []string
	for k := range m {
		ks = append(ks, k)
	}
	sort.Strings(ks)
	return ks
}

func must(b []byte, err error) []byte {
	if err != nil {
		panic(err)
	}
	return b
}
