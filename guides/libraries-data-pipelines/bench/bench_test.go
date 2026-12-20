package bench

import (
	"iter"
	"slices"
	"testing"

	"github.com/NerdMeNot/catena"
	"github.com/samber/lo"
	loi "github.com/samber/lo/it"
)

type Order struct {
	ID      int
	Country string
	Cents   int
	Paid    bool
}

// orders is 10,000 orders, two in three of them paid.
var orders = func() []Order {
	os := make([]Order, 10_000)
	for i := range os {
		os[i] = Order{ID: i, Country: "DE", Cents: i % 997, Paid: i%3 != 0}
	}
	return os
}()

const want = 3_309_988 // the sum of Cents over the paid orders, checked by every benchmark

var sink int

func check(b *testing.B, got int) {
	if got != want {
		b.Fatalf("got %d, want %d", got, want)
	}
	sink = got
}

// The same job five ways: keep the paid orders, take their cents, sum them.

func BenchmarkLoop(b *testing.B) {
	for b.Loop() {
		sum := 0
		for _, o := range orders {
			if o.Paid {
				sum += o.Cents
			}
		}
		check(b, sum)
	}
}

func BenchmarkLo(b *testing.B) {
	for b.Loop() {
		paid := lo.Filter(orders, func(o Order, _ int) bool { return o.Paid })
		cents := lo.Map(paid, func(o Order, _ int) int { return o.Cents })
		check(b, lo.Sum(cents))
	}
}

func BenchmarkLoIt(b *testing.B) {
	for b.Loop() {
		paid := loi.Filter(slices.Values(orders), func(o Order) bool { return o.Paid })
		cents := loi.Map(paid, func(o Order) int { return o.Cents })
		check(b, loi.Sum(cents))
	}
}

func filter[T any](seq iter.Seq[T], keep func(T) bool) iter.Seq[T] {
	return func(yield func(T) bool) {
		for v := range seq {
			if keep(v) && !yield(v) {
				return
			}
		}
	}
}

func mapSeq[T, U any](seq iter.Seq[T], f func(T) U) iter.Seq[U] {
	return func(yield func(U) bool) {
		for v := range seq {
			if !yield(f(v)) {
				return
			}
		}
	}
}

func BenchmarkStdIter(b *testing.B) {
	for b.Loop() {
		sum := 0
		for c := range mapSeq(filter(slices.Values(orders), func(o Order) bool { return o.Paid }), func(o Order) int { return o.Cents }) {
			sum += c
		}
		check(b, sum)
	}
}

func BenchmarkCatena(b *testing.B) {
	for b.Loop() {
		cents := catena.FromSlice(orders).
			Filter(func(o Order) bool { return o.Paid }).
			Map(func(o Order) int { return o.Cents })
		check(b, catena.Sum(cents))
	}
}
