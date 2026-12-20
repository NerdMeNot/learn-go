// The Go column of the idiom table, one numbered line per row.
package main

import (
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"slices"
	"strconv"
	"strings"
	"sync"
)

type Point struct{ X, Y int }

type Shape interface{ Area() float64 }

type Rect struct{ W, H float64 }

func (r Rect) Area() float64 { return r.W * r.H }

type User struct {
	Name  string `json:"name"`
	Email string `json:"email,omitempty"`
}

func Max[T cmp.Ordered](a, b T) T {
	if a > b {
		return a
	}
	return b
}

func describe(v any) string {
	switch x := v.(type) {
	case int:
		return "int " + strconv.Itoa(x)
	case string:
		return "string " + x
	default:
		return fmt.Sprintf("other %T", x)
	}
}

func main() {
	// 1. new ArrayList<>() and add
	list := []string{}
	list = append(list, "a", "b")
	fmt.Println(1, list, len(list))

	// 2. map.getOrDefault(k, 0)
	ages := map[string]int{"ana": 30}
	fmt.Println(2, ages["bo"])

	// 3. map.containsKey(k)
	_, ok := ages["ana"]
	fmt.Println(3, ok)

	// 4. new TreeMap<>(map).keySet(): sorted keys
	ages["cy"] = 41
	ages["bo"] = 25
	fmt.Println(4, slices.Sorted(maps.Keys(ages)))

	// 5. String.format and String.join
	fmt.Println(5, fmt.Sprintf("%s=%d", "ana", 30), strings.Join(list, ","))

	// 6. StringBuilder
	var sb strings.Builder
	for i := range 3 {
		fmt.Fprintf(&sb, "%d;", i)
	}
	fmt.Println(6, sb.String())

	// 7. stream().filter().map().toList()
	var squares []int
	for _, n := range []int{1, 2, 3, 4} {
		if n%2 == 0 {
			squares = append(squares, n*n)
		}
	}
	fmt.Println(7, squares)

	// 8. Collections.sort / list.sort(Comparator.comparing(...))
	words := []string{"pear", "fig", "apple"}
	slices.SortFunc(words, func(a, b string) int { return cmp.Compare(len(a), len(b)) })
	fmt.Println(8, words)

	// 9. record Point(int x, int y) and equals
	fmt.Println(9, Point{1, 2} == Point{1, 2}, Point{1, 2})

	// 10. interface + implements
	var s Shape = Rect{2, 3}
	fmt.Println(10, s.Area())

	// 11. <T extends Comparable<T>> T max(T a, T b)
	fmt.Println(11, Max(3, 7), Max("ana", "bo"))

	// 12. instanceof patterns / switch on type
	fmt.Println(12, describe(42), "|", describe("hi"), "|", describe(1.5))

	// 13. throw new IllegalArgumentException(...)
	_, err := strconv.Atoi("x1")
	fmt.Println(13, err)

	// 14. catch (NoSuchFileException e)
	_, err = os.Open("missing.txt")
	fmt.Println(14, errors.Is(err, fs.ErrNotExist))

	// 15. synchronized / AtomicInteger
	var mu sync.Mutex
	var wg sync.WaitGroup
	total := 0
	for range 100 {
		wg.Go(func() {
			mu.Lock()
			total++
			mu.Unlock()
		})
	}
	wg.Wait()
	fmt.Println(15, total)

	// 16. BlockingQueue between a producer and a consumer
	ch := make(chan int, 3)
	go func() {
		for i := range 3 {
			ch <- i * 10
		}
		close(ch)
	}()
	var got []int
	for v := range ch {
		got = append(got, v)
	}
	fmt.Println(16, got)

	// 17. @JsonProperty and a JSON library
	b, _ := json.Marshal(User{Name: "ana"})
	fmt.Println(17, string(b))

	// 18. Optional<String>
	name, found := lookup(2)
	fmt.Printf("18 %q %v\n", name, found)
}

func lookup(id int) (string, bool) {
	if id == 1 {
		return "ana", true
	}
	return "", false
}
