package main

import "fmt"

// markCenter puts an X in the middle square. It takes a pointer to the
// array, so it changes the caller's board instead of a copy.
func markCenter(board *[3][3]string) {
	board[1][1] = "X"
}

func main() {
	var board [3][3]string
	for r := range board {
		for c := range board[r] {
			board[r][c] = "."
		}
	}
	markCenter(&board)
	for _, row := range board {
		fmt.Println(row)
	}
}
