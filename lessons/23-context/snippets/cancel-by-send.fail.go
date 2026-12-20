package main

import "context"

func main() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	ctx.Done() <- struct{}{} // trying to cancel by sending on Done
}
