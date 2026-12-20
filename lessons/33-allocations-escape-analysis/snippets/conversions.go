package main

import (
	"fmt"
	"testing"
)

var (
	key    = []byte("apple")
	prices = map[string]int{"apple": 3, "pear": 4}
	keep   string
	price  int
	found  bool
)

func main() {
	fmt.Println("allocations, with key a []byte:")
	fmt.Println("  keep = string(key):        ", testing.AllocsPerRun(100, func() { keep = string(key) }))
	fmt.Println("  prices[string(key)]:       ", testing.AllocsPerRun(100, func() { price = prices[string(key)] }))
	fmt.Println("  prices[string(key)] = 5:   ", testing.AllocsPerRun(100, func() { prices[string(key)] = 5 }))
	fmt.Println("  string(key) == \"apple\":    ", testing.AllocsPerRun(100, func() { found = string(key) == "apple" }))
	fmt.Println("  switch string(key):        ", testing.AllocsPerRun(100, func() {
		switch string(key) {
		case "apple", "pear":
			found = true
		}
	}))
	fmt.Println("  keep = string(key) + \"s\":  ", testing.AllocsPerRun(100, func() { keep = string(key) + "s" }))
	fmt.Println("  for range []byte(keep):    ", testing.AllocsPerRun(100, func() {
		for _, b := range []byte(keep) {
			price += int(b)
		}
	}))
}
