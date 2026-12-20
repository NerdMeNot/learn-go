// A meeting at 9am in London, printed for a colleague in Tokyo and then for London again.
package main

import (
	"fmt"
	_ "time/tzdata"

	"github.com/dromara/carbon/v2"
)

func main() {
	meeting := carbon.Parse("2026-12-18 09:00:00", "Europe/London")

	fmt.Println("for London:", meeting.ToDateTimeString())
	fmt.Println("for Tokyo: ", meeting.ToDateTimeString("Asia/Tokyo"))
	fmt.Println("for London:", meeting.ToDateTimeString())

	fmt.Println("\nthe same, printing a copy")
	meeting = carbon.Parse("2026-12-18 09:00:00", "Europe/London")

	fmt.Println("for London:", meeting.ToDateTimeString())
	fmt.Println("for Tokyo: ", meeting.Copy().ToDateTimeString("Asia/Tokyo"))
	fmt.Println("for London:", meeting.ToDateTimeString())

	fmt.Println("\nand with a typo in the timezone")
	fmt.Printf("for Tokyo:  %q\n", meeting.ToDateTimeString("Asia/Tokio"))
	fmt.Printf("for London: %q\n", meeting.ToDateTimeString())
	fmt.Println("meeting.Error:", meeting.Error)
}
