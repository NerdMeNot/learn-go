// The Go column of the idiom table, one numbered line per row.
package main

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"
	"sync"
	"time"
)

type User struct {
	Name  string `json:"name"`
	Email string `json:"email,omitempty"`
}

type Shape interface{ Area() float64 }

type Rect struct{ W, H float64 }

func (r Rect) Area() float64 { return r.W * r.H }

var ErrNotFound = errors.New("not found")

func First[T any](xs []T) (T, bool) {
	var zero T
	if len(xs) == 0 {
		return zero, false
	}
	return xs[0], true
}

func fetch(ctx context.Context, id int) (string, error) {
	select {
	case <-time.After(10 * time.Millisecond):
		return fmt.Sprint("user ", id), nil
	case <-ctx.Done():
		return "", ctx.Err()
	}
}

func main() {
	// 1. const and let
	const limit = 10
	n := 5
	n++
	fmt.Println(1, limit, n)

	// 2. const xs: number[] = []; xs.push(1, 2)
	xs := []int{}
	xs = append(xs, 1, 2)
	fmt.Println(2, xs, len(xs))

	// 3. xs.map(x => x * 2).filter(x => x > 2)
	var out []int
	for _, x := range xs {
		if x*2 > 2 {
			out = append(out, x*2)
		}
	}
	fmt.Println(3, out)

	// 4. new Map<string, number>(), m.get(k) ?? 0, m.has(k)
	ages := map[string]int{"ana": 30}
	_, has := ages["bo"]
	fmt.Println(4, ages["bo"], has)

	// 5. [...m.keys()].sort()
	ages["cy"], ages["bo"] = 41, 25
	fmt.Println(5, slices.Sorted(maps.Keys(ages)))

	// 6. `${name} is ${age}`
	fmt.Println(6, fmt.Sprintf("%s is %d", "ana", 30))

	// 7. s.split(","), parts.join("-"), s.includes("b")
	parts := strings.Split("a,b,c", ",")
	fmt.Println(7, strings.Join(parts, "-"), strings.Contains("abc", "b"))

	// 8. words.sort((a, b) => a.length - b.length)
	words := []string{"pear", "fig", "apple"}
	slices.SortFunc(words, func(a, b string) int { return cmp.Compare(len(a), len(b)) })
	fmt.Println(8, words)

	// 9. { ...user, name: "bo" }
	u := User{Name: "ana", Email: "a@x"}
	u2 := u
	u2.Name = "bo"
	fmt.Println(9, u.Name, u2.Name, u2.Email)

	// 10. interface Shape { area(): number }, class Rect implements Shape
	var s Shape = Rect{2, 3}
	fmt.Println(10, s.Area())

	// 11. function first<T>(xs: T[]): T | undefined
	f, ok := First([]string{"x", "y"})
	_, ok2 := First([]int{})
	fmt.Println(11, f, ok, ok2)

	// 12. throw new NotFoundError(); if (e instanceof NotFoundError)
	err := fmt.Errorf("load user 7: %w", ErrNotFound)
	fmt.Println(12, err, errors.Is(err, ErrNotFound))

	// 13. await Promise.all([fetch(1), fetch(2), fetch(3)])
	results := make([]string, 3)
	var wg sync.WaitGroup
	for i := range 3 {
		wg.Go(func() { results[i], _ = fetch(context.Background(), i+1) })
	}
	wg.Wait()
	fmt.Println(13, results)

	// 14. fetch(url, { signal: AbortSignal.timeout(5) })
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Millisecond)
	defer cancel()
	_, err = fetch(ctx, 9)
	fmt.Println(14, err)

	// 15. setTimeout(fn, 10)
	done := make(chan bool)
	time.AfterFunc(10*time.Millisecond, func() { done <- true })
	fmt.Println(15, <-done)

	// 16. JSON.stringify and JSON.parse
	b, _ := json.Marshal(User{Name: "ana"})
	var back User
	err = json.Unmarshal(b, &back)
	fmt.Println(16, string(b), back.Name, err)

	// 17. a field that was never set: undefined in TypeScript
	var empty User
	fmt.Printf("17 %q %v\n", empty.Name, empty.Name == "")

	// 18. try { ... } finally { cleanup() }
	func() {
		defer fmt.Println(18, "cleanup")
		fmt.Println(18, "work")
	}()
}
