package bank

import "testing"

func TestDepositWithdraw(t *testing.T) {
	var a Account
	if !a.Deposit(500) {
		t.Fatal("Deposit(500) = false, want true")
	}
	if !a.Withdraw(200) {
		t.Fatal("Withdraw(200) = false, want true")
	}
	if a.Balance() != 300 {
		t.Fatalf("Balance() = %d, want 300", a.Balance())
	}
}

func TestRefusals(t *testing.T) {
	var a Account
	a.Deposit(100)
	for _, c := range []struct {
		name string
		ok   bool
	}{
		{"Deposit(0)", a.Deposit(0)},
		{"Deposit(-5)", a.Deposit(-5)},
		{"Withdraw(0)", a.Withdraw(0)},
		{"Withdraw(101)", a.Withdraw(101)},
	} {
		if c.ok {
			t.Errorf("%s = true, want false", c.name)
		}
	}
	if a.Balance() != 100 {
		t.Fatalf("Balance() = %d after refused calls, want 100", a.Balance())
	}
}

// Slice elements have addresses, so a pointer method changes the element
// itself, not a copy.
func TestAccountsInASlice(t *testing.T) {
	accounts := make([]Account, 3)
	for i := range accounts {
		accounts[i].Deposit(10 * (i + 1))
	}
	for i, a := range accounts {
		if a.Balance() != 10*(i+1) {
			t.Errorf("accounts[%d].Balance() = %d, want %d", i, a.Balance(), 10*(i+1))
		}
	}
}
