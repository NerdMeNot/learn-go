package shop

import (
	"encoding/json"
	"net/http"
	"regexp"
	"sort"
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
	s.mu.Lock()
	defer s.mu.Unlock()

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

	// Sort a copy of the catalogue, then take the first matches.
	items := make([]Product, len(s.products))
	copy(items, s.products)
	sort.Slice(items, func(i, j int) bool { return less(&items[i], &items[j], q.Get("sort")) })

	res := Result{Items: []Product{}}
	for _, p := range items {
		if category != "" && p.Category != category {
			continue
		}
		if p.Price > maxPrice || p.Rating < minRating {
			continue
		}
		if term != "" && !strings.Contains(strings.ToLower(p.Name), term) {
			continue
		}
		res.Count++
		if len(res.Items) < limit {
			res.Items = append(res.Items, p)
		}
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(res)
}

func less(a, b *Product, by string) bool {
	switch by {
	case "price":
		if a.Price != b.Price {
			return a.Price < b.Price
		}
	case "rating":
		if a.Rating != b.Rating {
			return a.Rating > b.Rating
		}
	case "name":
		if a.Name != b.Name {
			return a.Name < b.Name
		}
	}
	return a.ID < b.ID
}
