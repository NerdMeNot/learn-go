package main

import "testing"

func TestLimitItems(t *testing.T) {
	items := catalog()
	tests := []struct {
		name  string
		limit int
		want  int
	}{
		{"zero means no limit", 0, len(items)},
		{"negative means no limit", -1, len(items)},
		{"limit smaller than list", 3, 3},
		{"limit equal to list", len(items), len(items)},
		{"limit larger than list", len(items) + 10, len(items)},
		{"limit of one", 1, 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := limitItems(items, tt.limit)
			if len(got) != tt.want {
				t.Fatalf("limitItems(_, %d) returned %d items, want %d", tt.limit, len(got), tt.want)
			}
			for i := range got {
				if got[i] != items[i] {
					t.Errorf("item %d = %v, want %v", i, got[i], items[i])
				}
			}
		})
	}
}
