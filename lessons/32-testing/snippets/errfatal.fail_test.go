package user

import "testing"

func TestParseError(t *testing.T) {
	u, err := Parse("ana,30")
	if err != nil {
		t.Errorf("Parse: %v", err) // reports, and carries on with a zero User
	}
	if u.Name != "ana" {
		t.Errorf("Name = %q, want %q", u.Name, "ana")
	}
	if u.Age != 30 {
		t.Errorf("Age = %d, want 30", u.Age)
	}
}

func TestParseFatal(t *testing.T) {
	u, err := Parse("ana,30")
	if err != nil {
		t.Fatalf("Parse: %v", err) // reports, and stops this test here
	}
	if u.Name != "ana" {
		t.Errorf("Name = %q, want %q", u.Name, "ana")
	}
}
