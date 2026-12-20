package main

import "fmt"

func main() {
	tray := make(chan string, 2) // room for two notifications

	for _, note := range []string{"Asha texted", "Ben texted", "battery low"} {
		select {
		case tray <- note:
			fmt.Println("kept:", note)
		default: // the tray is full: don't wait
			fmt.Println("no room, dropped:", note)
		}
	}

	for range 3 {
		select {
		case note := <-tray:
			fmt.Println("read:", note)
		default: // the tray is empty: don't wait
			fmt.Println("nothing waiting")
		}
	}
}
