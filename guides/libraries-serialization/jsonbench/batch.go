package main

// batch is 200 orders, about 33 KB of JSON.
var batch = func() []Order {
	out := make([]Order, 200)
	for i := range out {
		out[i] = sample
		out[i].ID = int64(i)
	}
	return out
}()
