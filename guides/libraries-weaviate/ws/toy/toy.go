// Package toy is a stand-in for an embedding model, so the programs can run with no API key
// and no model. It knows four kinds of food and a handful of words for each, and that list was
// written by hand. A real model learns this from huge amounts of text.
package toy

import (
	"math"
	"strings"
	"unicode"
)

// Dims is the length of every vector: one slot per kind of food.
const Dims = 4

// Slot 0 is "noodles", 1 is "soup", 2 is "something sweet", 3 is "salad".
var ideas = map[string]int{
	"noodles": 0, "pasta": 0, "spaghetti": 0, "linguine": 0, "macaroni": 0, "ramen": 0,
	"soup": 1, "broth": 1, "stew": 1, "chowder": 1, "warming": 1, "hot": 1,
	"cake": 2, "sweet": 2, "dessert": 2, "pudding": 2, "chocolate": 2, "sugar": 2,
	"salad": 3, "greens": 3, "lettuce": 3, "crunchy": 3, "fresh": 3, "raw": 3,
}

// Embed counts how many words of each kind the text has, then scales the vector to length 1.
func Embed(text string) []float32 {
	v := make([]float32, Dims)
	words := strings.FieldsFunc(strings.ToLower(text), func(r rune) bool { return !unicode.IsLetter(r) })
	var sum float32
	for _, w := range words {
		if slot, ok := ideas[w]; ok {
			v[slot]++
		}
	}
	for _, x := range v {
		sum += x * x
	}
	if sum == 0 {
		return v
	}
	n := float32(math.Sqrt(float64(sum)))
	for i := range v {
		v[i] /= n
	}
	return v
}

// Recipe is one thing the programs store.
type Recipe struct {
	Title   string `json:"title"`
	Text    string `json:"text"`
	Minutes int    `json:"minutes"`
}

// Recipes is the little cookbook every program searches.
var Recipes = []Recipe{
	{"Spaghetti aglio e olio", "Spaghetti tossed with garlic and olive oil.", 20},
	{"Minestrone", "A thick vegetable broth, served hot.", 45},
	{"Tiramisu", "A sweet dessert of coffee and cream.", 40},
	{"Caesar salad", "Crunchy lettuce, fresh and raw.", 10},
	{"Ramen", "Noodles in a hot, rich broth.", 30},
	{"Chocolate pudding", "A sugar-sweet pudding.", 15},
}
