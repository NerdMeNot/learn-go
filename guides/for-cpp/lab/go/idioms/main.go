package main

import (
	"cmp"
	"errors"
	"fmt"
	"maps"
	"os"
	"slices"
	"strconv"
	"strings"
)

type Shape interface{ Area() float64 }

type Rect struct{ W, H float64 }

func (r Rect) Area() float64 { return r.W * r.H }

type Counter struct{ n int }

func (c *Counter) Inc() { c.n++ }

func main() {
	// auto x = 5; x += 1;
	x := 5
	x++
	fmt.Println("1:", x)

	// std::vector<int> v{3, 1, 2}; v.push_back(4);
	v := []int{3, 1, 2}
	v = append(v, 4)
	fmt.Println("2:", v, len(v))

	// std::sort(v.begin(), v.end());
	slices.Sort(v)
	fmt.Println("3:", v)

	// for (const auto& x : v)
	sum := 0
	for _, n := range v {
		sum += n
	}
	fmt.Println("4:", sum)

	// std::unordered_map<std::string, int> m; m["a"]++;
	m := map[string]int{}
	m["a"]++
	m["b"] += 2
	// if (auto it = m.find("a"); it != m.end())
	if n, ok := m["a"]; ok {
		fmt.Println("5:", n)
	}
	keys := slices.Sorted(maps.Keys(m))
	fmt.Println("6:", keys)

	// std::string s = std::to_string(42) + "!";
	s := strconv.Itoa(42) + "!"
	fmt.Println("7:", s)

	// std::format("{}-{}", a, b)
	fmt.Println("8:", fmt.Sprintf("%s-%d", "id", 7))

	// s.find("lo") != std::string::npos
	fmt.Println("9:", strings.Contains("hello", "lo"), strings.Index("hello", "lo"))

	// std::unique_ptr<Rect> p = std::make_unique<Rect>(...);
	p := &Rect{W: 2, H: 3}
	fmt.Println("10:", p.Area())

	// struct Shape { virtual double area() const = 0; };
	var sh Shape = Rect{W: 1, H: 4}
	fmt.Println("11:", sh.Area())

	// void inc() { n++; } on a class
	c := Counter{}
	c.Inc()
	c.Inc()
	fmt.Println("12:", c.n)

	// std::optional<int> / a (value, ok) pair
	idx, found := slices.BinarySearch(v, 3)
	fmt.Println("13:", idx, found)

	// throw std::runtime_error("bad input");
	err := errors.New("bad input")
	fmt.Println("14:", err)

	// std::ifstream f("missing.txt"); if (!f) ...
	_, err = os.Open("missing.txt")
	fmt.Println("15:", errors.Is(err, os.ErrNotExist))

	// enum class Color { Red, Green };
	const (
		Red = iota
		Green
	)
	fmt.Println("16:", Red, Green)

	// std::sort with a lambda comparator
	words := []string{"pear", "fig", "apple"}
	slices.SortFunc(words, func(a, b string) int { return cmp.Compare(len(a), len(b)) })
	fmt.Println("17:", words)

	// auto [q, r] = std::div(17, 5);
	q, r := divmod(17, 5)
	fmt.Println("18:", q, r)
}

func divmod(a, b int) (int, int) { return a / b, a % b }
