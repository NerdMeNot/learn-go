package bank

// Account holds a balance in cents. Its zero value is an empty account.
type Account struct {
	balance int
}

// Deposit adds amount to the balance. An amount of zero or less changes
// nothing and returns false.
func (a *Account) Deposit(amount int) bool {
	if amount <= 0 {
		return false
	}
	a.balance += amount
	return true
}

// Withdraw takes amount out of the balance. It returns false, and changes
// nothing, if the amount is zero or less or more than the balance.
func (a *Account) Withdraw(amount int) bool {
	if amount <= 0 || amount > a.balance {
		return false
	}
	a.balance -= amount
	return true
}

// Balance reports the balance.
func (a Account) Balance() int {
	return a.balance
}
