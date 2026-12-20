package main

import "testing"

func TestLogin(t *testing.T) {
	d := NewDirectory()
	d.Add(User{Name: "ada"})
	d.Login("ada")
	d.Login("ada")
	d.Login("newcomer")
	if got := d.Logins("ada"); got != 2 {
		t.Fatalf("ada logins = %d, want 2", got)
	}
	if got := d.Logins("newcomer"); got != 1 {
		t.Fatalf("newcomer logins = %d, want 1", got)
	}
}
