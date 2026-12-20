package main

import (
	"testing"
	"testing/synctest"
	"time"
)

func TestCacheExpiry(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		c := NewCache(10 * time.Minute)
		c.Set("session", "ana")

		time.Sleep(10 * time.Minute) // fake time: no real waiting
		if _, ok := c.Get("session"); !ok {
			t.Fatal("expired at exactly its ttl; want it kept until after")
		}
		time.Sleep(time.Nanosecond)
		if _, ok := c.Get("session"); ok {
			t.Fatal("still there after its ttl")
		}
		t.Log("the clock in the bubble says", time.Now().UTC())
	})
}
