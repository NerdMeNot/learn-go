package main

import (
	"fmt"
	"time"

	"github.com/jinzhu/now"
)

func main() {
	t := time.Date(2026, time.December, 18, 15, 4, 5, 0, time.UTC)

	cfg := &now.Config{WeekStartDay: time.Monday}
	fmt.Println("start of week:", cfg.With(t).BeginningOfWeek().Format("Mon 2 Jan"))

	p, err := cfg.With(t).Parse("2026-12-21")
	fmt.Println("parse:", p.Format("Mon 2 Jan 2006"), err)

	cfg.TimeFormats = now.TimeFormats
	p, err = cfg.With(t).Parse("2026-12-21")
	fmt.Println("with the default formats:", p.Format("Mon 2 Jan 2006"), err)
}
