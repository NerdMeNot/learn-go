package main

import (
	"fmt"

	"charm.land/bubbles/v2/progress"
)

func main() {
	bar := progress.New(progress.WithWidth(20))
	cmd := bar.SetPercent(0.5)

	fmt.Printf("Percent()           %v\n", bar.Percent())
	fmt.Printf("View() right away   %s\n", bar.View())
	fmt.Printf("ViewAs(0.5)         %s\n", bar.ViewAs(0.5))

	// The runtime would now deliver one FrameMsg after another.
	frames := 0
	for cmd != nil {
		bar, cmd = bar.Update(cmd())
		frames++
	}
	fmt.Printf("View() after %d frames %s\n", frames, bar.View())
}
