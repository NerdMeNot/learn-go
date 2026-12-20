package bank

// Account holds a balance in cents. Its zero value is an empty account.
type Account struct {
	balance int
}

// Deposit adds amount to the balance. An amount of zero or less changes
// nothing and returns false.
func (a *Account) Deposit(amount int) bool {
	panic("TODO: refuse amount <= 0; otherwise add it to a.balance")
}

// Withdraw takes amount out of the balance. It returns false, and changes
// nothing, if the amount is zero or less or more than the balance.
func (a *Account) Withdraw(amount int) bool {
	panic("TODO: refuse amount <= 0 or amount > a.balance; otherwise subtract it")
}

// Balance reports the balance.
func (a Account) Balance() int {
	panic("TODO: return a.balance")
}
