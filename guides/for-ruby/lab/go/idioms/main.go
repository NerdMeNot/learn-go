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

type Status string

const Active Status = "active"

type Point struct {
	X, Y int
}

func (p Point) Dist2() int { return p.X*p.X + p.Y*p.Y }

// each takes a function where Ruby would take a block.
func each(xs []int, f func(int)) {
	for _, x := range xs {
		f(x)
	}
}

func main() {
	// xs.select(&:odd?).map { |x| x * x }
	xs := []int{1, 2, 3, 4, 5}
	var odd []int
	for _, x := range xs {
		if x%2 == 1 {
			odd = append(odd, x*x)
		}
	}
	fmt.Println(odd)

	// if count (0 is truthy in Ruby)
	count := 0
	if count != 0 {
		fmt.Println("some")
	} else {
		fmt.Println("zero")
	}

	// name ||= "guest"
	var name string
	if name == "" {
		name = "guest"
	}
	fmt.Println(name)

	// 5.times { |i| ... }
	for i := range 3 {
		fmt.Print(i, " ")
	}
	fmt.Println()

	// 7.fdiv(2) and 7 / 2
	fmt.Println(7.0/2, 7/2)

	// 2 ** 70
	fmt.Println(new(big.Int).Lsh(big.NewInt(1), 70))

	// h.fetch("bob", 0) and h.key?("bob")
	h := map[string]int{"ana": 31}
	age, ok := h["bob"]
	fmt.Println(age, ok)

	// counts = Hash.new(0); words.each { |w| counts[w] += 1 }
	counts := map[string]int{}
	for _, w := range strings.Fields("the cat the hat") {
		counts[w]++
	}
	fmt.Println(counts)

	// counts.keys.sort
	fmt.Println(slices.Sorted(maps.Keys(counts)))

	// words.each_with_index { |w, i| ... }
	for i, w := range []string{"a", "b"} {
		fmt.Print(i, "=", w, ";")
	}
	fmt.Println()

	// words.join(", ") and s.split(",")
	fmt.Println(strings.Join([]string{"a", "b", "c"}, ", "), strings.Split("x,y", ","))

	// "#{name}-#{format('%03d', n)}"
	fmt.Printf("%s-%03d\n", "id", 7)

	// xs.max and xs.sum
	sum := 0
	for _, x := range xs {
		sum += x
	}
	fmt.Println(slices.Max(xs), sum)

	// seen = Set.new; seen << "go"; seen.include?("go")
	seen := map[string]bool{}
	seen["go"] = true
	fmt.Println(seen["go"], seen["rb"])

	// :active
	fmt.Println(Active)

	// Integer("42") with rescue ArgumentError
	if v, err := strconv.Atoi("42"); err == nil {
		fmt.Println(v + 1)
	}

	// raise ArgumentError, "bad input"
	err := errors.New("bad input")
	fmt.Println(err)

	// File.open(path) { |f| ... }
	f, err := os.Open("go.mod")
	if err == nil {
		defer f.Close()
		fmt.Println("opened")
	}

	// Point = Struct.new(:x, :y) with a method
	p := Point{X: 3, Y: 4}
	fmt.Println(p, p.Dist2())

	// xs.each { |x| total += x } with yield
	total := 0
	each(xs, func(x int) { total += x })
	fmt.Println(total)

	// { name: "ana" }.to_json
	out, _ := json.Marshal(map[string]string{"name": "ana"})
	fmt.Println(string(out))
}
