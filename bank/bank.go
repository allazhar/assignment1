package bank

import (
	"fmt"
)

// B1
type BankAccount struct {
	AccountNumber int
	HolderName    string
	Balance       float64
	Transactions  []string
}

// B2
func (b *BankAccount) Deposit(amount float64) error {
	if amount <= 0 {
		return fmt.Errorf("amount must be greater than 0.")
	}
	b.Balance += amount
	b.Transactions = append(b.Transactions, fmt.Sprintf("Deposit: +%.2f", amount))
	return nil
}

// B3
func (b *BankAccount) Withdraw(amount float64) error {
	if amount <= 0 {
		return fmt.Errorf("amount must be greater than 0.")
	}
	if amount > b.Balance {
		return fmt.Errorf("amount not more than the balance.")
	}
	b.Balance -= amount
	b.Transactions = append(b.Transactions, fmt.Sprintf("Deposit: -%.2f", amount))
	return nil
}

// B4
func (b BankAccount) GetBalance() float64 {
	return b.Balance
}

// B5
func (b BankAccount) PrintTransaction() {
	if len(b.Transactions) == 0 {
		fmt.Printf("No transaction\n")
		return
	}
	for i, tx := range b.Transactions {
		fmt.Printf("%d. %s\n", i+1, tx)
	}
}
