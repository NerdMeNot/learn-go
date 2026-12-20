package final

import "testing"

func TestPlateWithTheMenuWeHave(t *testing.T) {
	check(t, 4)
}

func TestPlateWithAnyMenu(t *testing.T) {
	for dishes := range 10 {
		check(t, dishes)
	}
}

func check(t *testing.T, dishes int) {
	t.Helper()
	var lunch []string
	for range dishes {
		lunch = append(lunch, "soup")
	}

	vegetarian := Plate(lunch, "mushroom risotto")
	Plate(lunch, "roast chicken")

	if got := vegetarian[dishes]; got != "mushroom risotto" {
		t.Errorf("%d dishes on the menu: the vegetarian got %s", dishes, got)
	}
}
