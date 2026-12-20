package main

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
)

// One line of output per row of the idiom table, in the same order.

type Shape interface{ Area() float64 }

type Square struct{ Side float64 }

func (s Square) Area() float64 { return s.Side * s.Side }

func Max[T cmp.Ordered](a, b T) T {
	if a > b {
		return a
	}
	return b
}

type Account struct {
	Owner   string // exported: other packages can read it
	balance int    // unexported: only this package can
}

func (a *Account) Balance() int { return a.balance }

func main() {
	// var x = 5;
	x := 5
	fmt.Println("x:", x)

	// int.Parse
	n, err := strconv.Atoi("42")
	fmt.Println("atoi:", n, err)

	// throw / catch (FileNotFoundException)
	_, err = os.Open("missing.txt")
	err = fmt.Errorf("load config: %w", err)
	fmt.Println("wrapped:", err)
	fmt.Println("is not exist:", errors.Is(err, fs.ErrNotExist))

	// using var f = ...; becomes defer f.Close()
	f, err := os.CreateTemp("", "demo")
	if err == nil {
		defer os.Remove(f.Name())
		defer f.Close()
		fmt.Println("temp file opened")
	}

	// List<int> and Add
	xs := []int{3, 1, 2}
	xs = append(xs, 5)
	fmt.Println("append:", xs)

	// Where(x => x > 1).ToList()
	var big []int
	for _, v := range xs {
		if v > 1 {
			big = append(big, v)
		}
	}
	fmt.Println("filter:", big)

	// Sort, Contains
	slices.Sort(xs)
	fmt.Println("sorted:", xs, "contains 3:", slices.Contains(xs, 3))

	// Dictionary and TryGetValue
	ages := map[string]int{"ana": 31}
	if age, ok := ages["ana"]; ok {
		fmt.Println("ana:", age)
	}

	// foreach with an index
	for i, w := range []string{"a", "b"} {
		fmt.Print(i, "=", w, " ")
	}
	fmt.Println()

	// $"{name} is {age}" and string.Join
	fmt.Println(fmt.Sprintf("%s is %d", "ana", 31), strings.Join([]string{"a", "b"}, ", "))

	// interface IShape, no `implements`
	var s Shape = Square{Side: 2}
	fmt.Println("area:", s.Area())

	// where T : IComparable<T>
	fmt.Println("max:", Max(3, 7), Max("a", "b"))

	// public / private by capital letter; a property becomes a method
	acc := &Account{Owner: "ana", balance: 10}
	fmt.Println("owner:", acc.Owner, "balance:", acc.Balance())

	// switch expression
	day := "sat"
	switch day {
	case "sat", "sun":
		fmt.Println("weekend")
	default:
		fmt.Println("weekday")
	}

	// await Task.WhenAll
	results := make([]int, 3)
	var wg sync.WaitGroup
	for i := range 3 {
		wg.Go(func() { results[i] = i * i })
	}
	wg.Wait()
	fmt.Println("results:", results)

	// lock (obj) { ... }
	var mu sync.Mutex
	total := 0
	mu.Lock()
	total++
	mu.Unlock()
	fmt.Println("total:", total)

	// Channel<T>
	ch := make(chan string, 1)
	ch <- "hello"
	fmt.Println("received:", <-ch)

	// CancellationToken with a timeout
	ctx, cancel := context.WithTimeout(context.Background(), time.Millisecond)
	defer cancel()
	<-ctx.Done()
	fmt.Println("ctx:", ctx.Err())

	// string? name = null;  Go strings cannot be null; the zero value is ""
	var name string
	fmt.Printf("name: %q\n", name)
}
