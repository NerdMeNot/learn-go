package example

import (
	"testing"

	"example/report"
)

func TestAllocs(t *testing.T) {
	tally := &report.Tally{}
	t.Log("ToWriter:", testing.AllocsPerRun(100, func() { report.ToWriter(tally, 12345) }))
	t.Log("ToTally: ", testing.AllocsPerRun(100, func() { report.ToTally(tally, 12345) }))
}
