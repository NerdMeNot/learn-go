package main

import (
	"context"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

type User struct {
	Name string
	Age  int
}

type Account struct {
	Name string
	Age  int
}

func (a Account) MarshalBinary() ([]byte, error) {
	return fmt.Appendf(nil, "%s,%d", a.Name, a.Age), nil
}

func main() {
	ctx := context.Background()
	rdb := redis.NewClient(&redis.Options{Addr: "localhost:6379"})
	defer rdb.Close()

	values := []struct {
		label string
		value any
	}{
		{"int", 42},
		{"float64", 3.5},
		{"bool true", true},
		{"nil", nil},
		{"time.Time", time.Date(2026, 12, 18, 9, 30, 0, 0, time.UTC)},
		{"[]byte", []byte("bytes")},
		{"struct", User{"Priya", 36}},
		{"struct with MarshalBinary", Account{"Priya", 36}},
		{"map", map[string]int{"a": 1}},
		{"[]string", []string{"a", "b"}},
	}

	for _, v := range values {
		err := rdb.Set(ctx, "k", v.value, 0).Err()
		if err != nil {
			fmt.Printf("%-26s error: %v\n", v.label, err)
			continue
		}
		fmt.Printf("%-26s stored %q\n", v.label, rdb.Get(ctx, "k").Val())
	}
}
