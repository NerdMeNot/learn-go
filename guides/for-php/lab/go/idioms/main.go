// One line of output per row of the idiom table on the page.
package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"math"
	"net/url"
	"os"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"
)

type Status string

const Active Status = "active"

type Point struct {
	X, Y int
}

func (p Point) Dist2() int { return p.X*p.X + p.Y*p.Y }

func main() {
	// array_map(fn($x) => $x * $x, array_filter($xs, fn($x) => $x % 2))
	xs := []int{1, 2, 3, 4, 5}
	var odd []int
	for _, x := range xs {
		if x%2 == 1 {
			odd = append(odd, x*x)
		}
	}
	fmt.Println(odd)

	// $name = $input ?? 'guest';
	var input string
	name := input
	if name == "" {
		name = "guest"
	}
	fmt.Println(name)

	// if ($items)
	var items []string
	if len(items) > 0 {
		fmt.Println("some")
	} else {
		fmt.Println("none")
	}

	// 7 / 2 and intdiv(7, 2)
	fmt.Println(7.0/2, 7/2)

	// PHP_INT_MAX + 1
	big := math.MaxInt64
	big++
	fmt.Println(big)

	// isset($ages['bob']) / array_key_exists('bob', $ages)
	ages := map[string]int{"ana": 31}
	age, ok := ages["bob"]
	fmt.Println(age, ok)

	// $counts[$w] = ($counts[$w] ?? 0) + 1;
	counts := map[string]int{}
	for _, w := range strings.Fields("the cat the hat") {
		counts[w]++
	}
	fmt.Println(counts)

	// ksort($counts); array_keys($counts)
	fmt.Println(slices.Sorted(maps.Keys(counts)))

	// foreach ($words as $i => $w)
	for i, w := range []string{"a", "b"} {
		fmt.Print(i, "=", w, ";")
	}
	fmt.Println()

	// implode(', ', $ws) and explode(',', $s)
	fmt.Println(strings.Join([]string{"a", "b", "c"}, ", "), strings.Split("x,y", ","))

	// sprintf('%s-%03d', $name, $n)
	fmt.Printf("%s-%03d\n", "id", 7)

	// [$a, $b] = [$b, $a];
	a, b := 1, 2
	a, b = b, a
	fmt.Println(a, b)

	// max($xs) and array_sum($xs)
	sum := 0
	for _, x := range xs {
		sum += x
	}
	fmt.Println(slices.Max(xs), sum)

	// in_array('go', $langs, true)
	fmt.Println(slices.Contains([]string{"php", "go"}, "go"))

	// strlen($s) and mb_strlen($s)
	s := "héllo"
	fmt.Println(len(s), utf8.RuneCountInString(s))

	// enum Status: string { case Active = 'active'; }
	fmt.Println(Active)

	// (int) $s, or filter_var($s, FILTER_VALIDATE_INT)
	if v, err := strconv.Atoi("42"); err == nil {
		fmt.Println(v + 1)
	}

	// throw new InvalidArgumentException('bad input');
	err := errors.New("bad input")
	fmt.Println(err)

	// $f = fopen($path, 'r'); ... fclose($f);
	f, err := os.Open("go.mod")
	if err == nil {
		defer f.Close()
		fmt.Println("opened")
	}

	// class Point { public function dist2(): int { ... } }
	p := Point{X: 3, Y: 4}
	fmt.Println(p, p.Dist2())

	// $_GET['q']
	u, _ := url.Parse("/search?q=go")
	fmt.Println(u.Query().Get("q"))

	// json_encode(['name' => 'ana'])
	out, _ := json.Marshal(map[string]string{"name": "ana"})
	fmt.Println(string(out))
}
