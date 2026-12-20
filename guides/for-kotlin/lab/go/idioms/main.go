// The Go column of the idiom table, one numbered line per row.
package main

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"sync"
	"time"
)

type Point struct{ X, Y int }

type Level int

const (
	Low Level = iota
	Medium
	High
)

type User struct {
	Name  string `json:"name"`
	Email string `json:"email,omitempty"`
}

var ErrNotFound = errors.New("not found")

func Max[T cmp.Ordered](a, b T) T {
	if a > b {
		return a
	}
	return b
}

var config = sync.OnceValue(func() string {
	fmt.Println(17, "loading config (runs once)")
	return "prod"
})

func load(id int) (string, error) {
	if id != 1 {
		return "", fmt.Errorf("load user %d: %w", id, ErrNotFound)
	}
	return "ana", nil
}

func main() {
	// 1. val and var
	const limit = 10
	x := 5
	x++
	fmt.Println(1, limit, x)

	// 2. mutableListOf(1, 2) and add
	xs := []int{1, 2}
	xs = append(xs, 3)
	fmt.Println(2, xs)

	// 3. mapOf("ana" to 30) and map["bo"] ?: 0
	ages := map[string]int{"ana": 30}
	fmt.Println(3, ages["ana"], ages["bo"])

	// 4. "$name is $age"
	fmt.Println(4, fmt.Sprintf("%s is %d", "ana", 30))

	// 5. filter { } and map { }
	var evens []int
	for _, n := range []int{1, 2, 3, 4} {
		if n%2 == 0 {
			evens = append(evens, n*10)
		}
	}
	fmt.Println(5, evens)

	// 6. sortedBy { it.length }
	words := []string{"pear", "fig", "apple"}
	sorted := slices.SortedFunc(slices.Values(words), func(a, b string) int {
		return cmp.Compare(len(a), len(b))
	})
	fmt.Println(6, sorted, words)

	// 7. data class Point and ==
	fmt.Println(7, Point{1, 2} == Point{1, 2}, Point{1, 2})

	// 8. enum class Level
	fmt.Println(8, Low, Medium, High)

	// 9. when (n) { in 1..9 -> ...; else -> ... }
	n := 42
	switch {
	case n >= 1 && n <= 9:
		fmt.Println(9, "one digit")
	default:
		fmt.Println(9, "more")
	}

	// 10. user?.name ?: "nobody"
	var u *User
	name := "nobody"
	if u != nil {
		name = u.Name
	}
	fmt.Println(10, name)

	// 11. throw / runCatching, and catching one kind of failure
	_, err := load(2)
	fmt.Println(11, err, errors.Is(err, ErrNotFound))

	// 12. fun <T : Comparable<T>> max(a: T, b: T)
	fmt.Println(12, Max(3, 7), Max("ana", "bo"))

	// 13. is and smart casts
	var v any = "hi"
	if s, ok := v.(string); ok {
		fmt.Println(13, strings.ToUpper(s))
	}

	// 14. launch { } inside a scope that waits
	var wg sync.WaitGroup
	out := make([]int, 3)
	for i := range 3 {
		wg.Go(func() { out[i] = i * i })
	}
	wg.Wait()
	fmt.Println(14, out)

	// 15. Channel<Int>() and for (v in channel)
	ch := make(chan int)
	go func() {
		for i := range 3 {
			ch <- i
		}
		close(ch)
	}()
	sum := 0
	for v := range ch {
		sum += v
	}
	fmt.Println(15, sum)

	// 16. withTimeout(50) { delay(1000) }
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	select {
	case <-time.After(time.Second):
		fmt.Println(16, "finished")
	case <-ctx.Done():
		fmt.Println(16, ctx.Err())
	}

	// 17. by lazy { } (or an object initialised once)
	fmt.Println(17, config(), config())

	// 18. @Serializable data class
	b, _ := json.Marshal(User{Name: "ana"})
	fmt.Println(18, string(b))
}
