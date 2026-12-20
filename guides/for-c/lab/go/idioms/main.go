// One line of output per row of the idiom table on the page.
package main

import (
	"errors"
	"fmt"
	"slices"
	"strconv"
)

type Point struct {
	X, Y int
}

type Color int

const (
	Red Color = iota
	Green
	Blue
)

const MaxUsers = 10

func apply(op func(int, int) int, a, b int) int { return op(a, b) }

func Max[T int | float64 | string](a, b T) T {
	if a > b {
		return a
	}
	return b
}

func parse(s string) (int, error) {
	n, err := strconv.Atoi(s)
	if err != nil {
		return 0, fmt.Errorf("parse %q: %w", s, err)
	}
	return n, nil
}

func cleanup() (order []string) {
	order = append(order, "open")
	defer func() { order = append(order, "close") }()
	order = append(order, "work")
	return order
}

func main() {
	x := 5
	fmt.Println("1. x =", x)

	var zeros [3]int
	fmt.Println("2. zero array:", zeros)

	sum := 0
	for i := 0; i < 4; i++ {
		sum += i
	}
	fmt.Println("3. for loop sum:", sum)

	n := 1
	for n < 100 {
		n *= 2
	}
	fmt.Println("4. while-style for:", n)

	buf := make([]int, 3)
	fmt.Println("5. make:", buf, len(buf))

	buf = append(buf, 7, 8)
	fmt.Println("6. append:", buf, len(buf))

	dst := make([]int, 2)
	copied := copy(dst, buf[3:])
	fmt.Println("7. copy:", dst, copied)

	fmt.Println("8. len of \"hello\":", len("hello"))
	words := []string{"ab", "ab"}
	fmt.Println("9. string ==:", words[0] == words[1])
	fmt.Println("10. Sprintf:", fmt.Sprintf("%s-%03d", "id", 7))

	v, err := strconv.Atoi("42")
	fmt.Println("11. Atoi:", v, err)

	p := Point{X: 1, Y: 2}
	pp := &p
	pp.X = 10
	fmt.Println("12-13. struct and pointer:", p, pp.Y)

	fmt.Println("14. const:", MaxUsers)
	fmt.Println("15. iota:", Red, Green, Blue)

	switch day := "sat"; day {
	case "sat", "sun":
		fmt.Println("16. switch: weekend")
	default:
		fmt.Println("16. switch: weekday")
	}

	fmt.Println("17. defer:", cleanup())
	fmt.Println("18. func value:", apply(func(a, b int) int { return a * b }, 6, 7))

	s := []int{3, 1, 2}
	slices.Sort(s)
	fmt.Println("19. slices.Sort:", s)

	_, err = parse("x")
	fmt.Println("20. error value:", err, errors.Is(err, strconv.ErrSyntax))
	fmt.Println("21. generics:", Max(3, 9), Max("go", "c"))
}
