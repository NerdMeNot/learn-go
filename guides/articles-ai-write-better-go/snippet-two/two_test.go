package main

import (
	"sync"
	"testing"
)

func TestTwoLoginsAtOnce(t *testing.T) {
	d := NewDirectory()

	var wg sync.WaitGroup
	wg.Go(func() { d.Login("ada") }) // ada, on their laptop
	wg.Go(func() { d.Login("ada") }) // ada, on their phone, at the same moment
	wg.Wait()

	if got := d.Logins("ada"); got != 2 {
		t.Errorf("ada logged in twice, we counted %d", got)
	}
}
