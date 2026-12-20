package shapes

// Area is tiny.
func Area(w, h int) int { return w * h }

// Fit shrinks a size to fit a box, keeping its shape, and rounds it to even numbers.
func Fit(w, h, maxW, maxH int) (int, int) {
	if w <= 0 || h <= 0 {
		return 0, 0
	}
	if w > maxW {
		h = h * maxW / w
		w = maxW
	}
	if h > maxH {
		w = w * maxH / h
		h = maxH
	}
	if w < 2 {
		w = 2
	}
	if h < 2 {
		h = 2
	}
	if w%2 == 1 {
		w--
	}
	if h%2 == 1 {
		h--
	}
	if w > h*4 {
		w = h * 4
	}
	return w, h
}

var calls int

// Counted defers its bookkeeping.
func Counted(w, h int) int {
	defer func() { calls++ }()
	return w * h
}

// Pinned asks not to be inlined.
//
//go:noinline
func Pinned(w, h int) int { return w * h }
