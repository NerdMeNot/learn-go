// One line of output per row of the idiom table on the page.
package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"math/big"
	"os"
	"slices"
	"strconv"
	"strings"
)

type Point struct {
	X, Y int
}

func (p Point) Dist2() int { return p.X*p.X + p.Y*p.Y }

func main() {
	// [x * x for x in xs if x % 2]
	xs := []int{1, 2, 3, 4, 5}
	var odd []int
	for _, x := range xs {
		if x%2 == 1 {
			odd = append(odd, x*x)
		}
	}
	fmt.Println(odd)

	// "even" if n % 2 == 0 else "odd"
	n := 7
	kind := "odd"
	if n%2 == 0 {
		kind = "even"
	}
	fmt.Println(kind)

	// if items:
	var items []string
	if len(items) > 0 {
		fmt.Println("some")
	} else {
		fmt.Println("none")
	}

	// 7 / 2 and 7 // 2
	fmt.Println(7.0/2, 7/2)

	// 2 ** 70
	fmt.Println(new(big.Int).Lsh(big.NewInt(1), 70))

	// d.get("bob", 0) and "bob" in d
	d := map[string]int{"ana": 31}
	age, ok := d["bob"]
	fmt.Println(age, ok)

	// counts[w] = counts.get(w, 0) + 1
	counts := map[string]int{}
	for _, w := range strings.Fields("the cat the hat") {
		counts[w]++
	}
	fmt.Println(counts)

	// sorted(d)
	fmt.Println(slices.Sorted(maps.Keys(counts)))

	// for i, w in enumerate(words):
	for i, w := range []string{"a", "b"} {
		fmt.Print(i, "=", w, ";")
	}
	fmt.Println()

	// ", ".join(words) and s.split(",")
	fmt.Println(strings.Join([]string{"a", "b", "c"}, ", "), strings.Split("x,y", ","))

	// f"{name}-{n:03d}"
	fmt.Printf("%s-%03d\n", "id", 7)

	// a, b = b, a
	a, b := 1, 2
	a, b = b, a
	fmt.Println(a, b)

	// max(xs) and sum(xs)
	sum := 0
	for _, x := range xs {
		sum += x
	}
	fmt.Println(slices.Max(xs), sum)

	// seen = set(); seen.add("go"); "go" in seen
	seen := map[string]bool{}
	seen["go"] = true
	fmt.Println(seen["go"], seen["py"])

	// int("42") inside try / except ValueError
	if v, err := strconv.Atoi("42"); err == nil {
		fmt.Println(v + 1)
	}

	// raise ValueError("bad input")
	err := errors.New("bad input")
	fmt.Println(err)

	// with open(path) as f:
	f, err := os.Open("go.mod")
	if err == nil {
		defer f.Close()
		fmt.Println("opened")
	}

	// @dataclass class Point / a method
	p := Point{X: 3, Y: 4}
	fmt.Println(p, p.Dist2())

	// json.dumps({"name": "ana"})
	out, _ := json.Marshal(map[string]string{"name": "ana"})
	fmt.Println(string(out))
}
