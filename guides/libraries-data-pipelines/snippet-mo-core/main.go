package main

import (
	"encoding/json"
	"fmt"
	"strconv"

	"github.com/samber/mo"
)

// env stands in for the environment: one good number, one bad one, one missing.
var env = map[string]string{"PORT": "8080", "WORKERS": "four"}

// lookup is an Option: a value, or none.
func lookup(key string) mo.Option[string] {
	v, ok := env[key]
	return mo.TupleToOption(v, ok)
}

// atoi is a Result: a value, or an error.
func atoi(s string) mo.Result[int] {
	return mo.TupleToResult(strconv.Atoi(s))
}

type settings struct {
	Timeout mo.Option[int] `json:"timeout,omitempty"`
	Retries mo.Option[int] `json:"retries,omitzero"`
}

func main() {
	fmt.Println("TIMEOUT, defaulted:", lookup("TIMEOUT").OrElse("30"))

	for _, key := range []string{"PORT", "WORKERS"} {
		r := atoi(lookup(key).OrEmpty())
		doubled := r.MapValue(func(n int) int { return n * 2 })
		fmt.Printf("%s: ok=%v doubled=%v or else=%d\n", key, r.IsOk(), doubled.OrEmpty(), r.OrElse(1))

		// The same conversion without the result package, by hand.
		label := mo.Err[string](r.Error())
		if n, err := r.Get(); err == nil {
			label = mo.Ok("port " + strconv.Itoa(n))
		}
		fmt.Printf("  label: %q, error: %v\n", label.OrEmpty(), label.Error())

		// Leaving mo is the Go shape again.
		if n, err := r.Get(); err != nil {
			fmt.Println("  Get:", err)
		} else {
			fmt.Println("  Get:", n)
		}
	}

	b, _ := json.Marshal(settings{})
	fmt.Println("both options none:", string(b))
	b, _ = json.Marshal(settings{Timeout: mo.Some(5), Retries: mo.Some(3)})
	fmt.Println("both options some:", string(b))
}
