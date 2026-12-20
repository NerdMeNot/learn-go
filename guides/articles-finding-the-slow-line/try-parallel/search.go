package shop

import (
	"cmp"
	"encoding/json"
	"net/http"
	"regexp"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"
)

// Result is what /search returns.
type Result struct {
	Count int       `json:"count"`
	Items []Product `json:"items"`
}

// Compiled once, when the program starts.
var validTerm = regexp.MustCompile(`^[a-z0-9 -]{0,40}$`)

// Search handles GET /search?q=&category=&max_price=&min_rating=&sort=&limit=
func (s *Store) Search(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	term := strings.ToLower(q.Get("q"))
	if !validTerm.MatchString(term) {
		http.Error(w, "bad query", http.StatusBadRequest)
		return
	}
	category := q.Get("category")
	maxPrice, err := strconv.ParseFloat(q.Get("max_price"), 64)
	if err != nil {
		maxPrice = 1e9
	}
	minRating, _ := strconv.ParseFloat(q.Get("min_rating"), 64)
	limit, err := strconv.Atoi(q.Get("limit"))
	if err != nil || limit <= 0 || limit > 100 {
		limit = 20
	}

	// Filter in parallel: one goroutine per CPU, each scanning its own part of
	// the catalogue, then join their matches.
	by := q.Get("sort")
	s.mu.RLock()
	parts := runtime.GOMAXPROCS(0)
	found := make([][]*Product, parts)
	var wg sync.WaitGroup
	for k := range parts {
		lo, hi := k*len(s.products)/parts, (k+1)*len(s.products)/parts
		wg.Go(func() {
			for i := lo; i < hi; i++ {
				p := &s.products[i]
				if category != "" && p.Category != category {
					continue
				}
				if p.Price > maxPrice || p.Rating < minRating {
					continue
				}
				if term != "" && !strings.Contains(p.lowerName, term) {
					continue
				}
				found[k] = append(found[k], p)
			}
		})
	}
	wg.Wait()
	matches := slices.Concat(found...)
	slices.SortFunc(matches, func(a, b *Product) int { return compare(a, b, by) })
	res := Result{Count: len(matches), Items: make([]Product, min(limit, len(matches)))}
	for i := range res.Items {
		res.Items[i] = *matches[i]
	}
	s.mu.RUnlock()

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(res)
}

func compare(a, b *Product, by string) int {
	var c int
	switch by {
	case "price":
		c = cmp.Compare(a.Price, b.Price)
	case "rating":
		c = cmp.Compare(b.Rating, a.Rating)
	case "name":
		c = strings.Compare(a.Name, b.Name)
	}
	if c != 0 {
		return c
	}
	return cmp.Compare(a.ID, b.ID)
}
