package shop

import (
	"cmp"
	"encoding/json"
	"net/http"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// Result is what /search returns.
type Result struct {
	Count int       `json:"count"`
	Items []Product `json:"items"`
}

// Search handles GET /search?q=&category=&max_price=&min_rating=&sort=&limit=
func (s *Store) Search(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	term := strings.ToLower(q.Get("q"))
	if !regexp.MustCompile(`^[a-z0-9 -]{0,40}$`).MatchString(term) {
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

	// Filter first, then sort only what matched.
	matches := []Product{}
	s.mu.RLock()
	for _, p := range s.products {
		if category != "" && p.Category != category {
			continue
		}
		if p.Price > maxPrice || p.Rating < minRating {
			continue
		}
		if term != "" && !strings.Contains(strings.ToLower(p.Name), term) {
			continue
		}
		matches = append(matches, p)
	}
	s.mu.RUnlock()
	by := q.Get("sort")
	slices.SortFunc(matches, func(a, b Product) int { return compare(&a, &b, by) })

	res := Result{Count: len(matches), Items: matches[:min(limit, len(matches))]}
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
