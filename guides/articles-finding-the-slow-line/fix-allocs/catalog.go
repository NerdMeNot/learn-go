package shop

import (
	"fmt"
	"math/rand/v2"
	"strings"
	"sync"
)

// Product is one item in the catalogue.
type Product struct {
	ID          int     `json:"id"`
	Name        string  `json:"name"`
	Category    string  `json:"category"`
	Price       float64 `json:"price"`
	Rating      float64 `json:"rating"`
	Stock       int     `json:"stock"`
	Description string  `json:"description"`

	lowerName string // Name in lower case, for search; not in the JSON
}

// Store holds the catalogue in memory. Prices change now and then (SetPrice):
// readers share the lock, and a writer has it alone.
type Store struct {
	mu       sync.RWMutex
	products []Product
}

var (
	adjectives = []string{"Compact", "Classic", "Heavy-Duty", "Folding", "Vintage", "Modern", "Rustic", "Slim"}
	materials  = []string{"Oak", "Steel", "Brass", "Ceramic", "Bamboo", "Glass", "Walnut", "Copper"}
	categories = map[string][]string{
		"kitchen": {"Kettle", "Pan", "Knife Set", "Cutting Board", "Mug"},
		"garden":  {"Planter", "Trowel", "Hose Reel", "Bench", "Lantern"},
		"office":  {"Desk Lamp", "Shelf", "Pen Holder", "Monitor Stand", "Chair"},
		"tools":   {"Hammer", "Wrench Set", "Toolbox", "Saw", "Drill Case"},
	}
	categoryOrder = []string{"kitchen", "garden", "office", "tools"}
)

// NewStore makes a catalogue of n products. The seed is fixed, so every run
// gets the same catalogue.
func NewStore(n int) *Store {
	r := rand.New(rand.NewPCG(1, 2))
	s := &Store{products: make([]Product, n)}
	for i := range s.products {
		cat := categoryOrder[r.IntN(len(categoryOrder))]
		nouns := categories[cat]
		name := fmt.Sprintf("%s %s %s", adjectives[r.IntN(len(adjectives))],
			materials[r.IntN(len(materials))], nouns[r.IntN(len(nouns))])
		s.products[i] = Product{
			ID:          i + 1,
			Name:        name,
			Category:    cat,
			Price:       float64(100+r.IntN(19900)) / 100,
			Rating:      float64(10+r.IntN(41)) / 10,
			Stock:       r.IntN(500),
			Description: fmt.Sprintf("A %s for everyday use. Item %d of our %s range.", name, i+1, cat),
			lowerName:   strings.ToLower(name),
		}
	}
	return s
}

// SetPrice changes one product's price.
func (s *Store) SetPrice(id int, price float64) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if id < 1 || id > len(s.products) {
		return false
	}
	s.products[id-1].Price = price
	return true
}
