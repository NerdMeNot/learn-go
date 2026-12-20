package main

func sum(in <-chan int) int {
	total := 0
	for v := range in {
		total += v
	}
	in <- total // send the answer back on the same channel?
	close(in)   // and close it when done?
	return total
}

func main() {
	ch := make(chan int)
	close(ch)
	sum(ch)
}
