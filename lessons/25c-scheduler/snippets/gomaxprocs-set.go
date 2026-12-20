package main

import (
	"fmt"
	"runtime"
)

func main() {
	fmt.Println("default:", runtime.GOMAXPROCS(0)) // 0 reads without changing

	prev := runtime.GOMAXPROCS(2) // set it; the runtime stops adjusting it by itself
	fmt.Println("set to 2, was:", prev, "now:", runtime.GOMAXPROCS(0))

	runtime.SetDefaultGOMAXPROCS() // Go 1.25: back to the default, and to automatic updates
	fmt.Println("after SetDefaultGOMAXPROCS:", runtime.GOMAXPROCS(0))
}
