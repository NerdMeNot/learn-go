// Package orders parses a one-line order such as "A1 apple:2:50 pear:1:75 #gift"
// (an id, then sku:quantity:cents for each line, then optional #tags) and totals it.
// It is the code every test on the page checks.
package orders

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
)

type Line struct {
	SKU   string
	Qty   int
	Cents int
}

type Order struct {
	ID    string
	Lines []Line
	Tags  []string // nil when the order has no tags
}

var ErrBadLine = errors.New("bad line")

// Parse reads one order. A malformed line item is an error that wraps ErrBadLine.
func Parse(s string) (Order, error) {
	fields := strings.Fields(s)
	if len(fields) == 0 {
		return Order{}, errors.New("empty order")
	}
	o := Order{ID: fields[0]}
	for _, f := range fields[1:] {
		if tag, ok := strings.CutPrefix(f, "#"); ok {
			o.Tags = append(o.Tags, tag)
			continue
		}
		parts := strings.Split(f, ":")
		if len(parts) != 3 {
			return Order{}, fmt.Errorf("line %q: %w", f, ErrBadLine)
		}
		qty, err1 := strconv.Atoi(parts[1])
		cents, err2 := strconv.Atoi(parts[2])
		if err1 != nil || err2 != nil || qty <= 0 {
			return Order{}, fmt.Errorf("line %q: %w", f, ErrBadLine)
		}
		o.Lines = append(o.Lines, Line{SKU: parts[0], Qty: qty, Cents: cents})
	}
	return o, nil
}

// Total is the order's price in cents.
func (o Order) Total() int {
	sum := 0
	for _, l := range o.Lines {
		sum += l.Qty * l.Cents
	}
	return sum
}

// Store is where Place saves an order: the interface the mock examples replace.
type Store interface {
	Save(ctx context.Context, o Order) error
}

// Place parses an order and saves it, refusing an order that costs nothing.
func Place(ctx context.Context, s Store, line string) (int, error) {
	o, err := Parse(line)
	if err != nil {
		return 0, err
	}
	if o.Total() == 0 {
		return 0, errors.New("order is free")
	}
	if err := s.Save(ctx, o); err != nil {
		return 0, fmt.Errorf("saving %s: %w", o.ID, err)
	}
	return o.Total(), nil
}
