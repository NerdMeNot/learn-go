package main

import "testing"

func TestRestock(t *testing.T) {
	items := []Item{{"a", 1}, {"b", 0}}
	Restock(items, 10)
	if items[0].Stock != 11 || items[1].Stock != 10 {
		t.Fatalf("stock after Restock = %v, want [a: 11 b: 10]", items)
	}
}
