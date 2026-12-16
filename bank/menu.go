package bank

import "fmt"

func (b *BankAccount) RunMenu() {
	for {
		fmt.Printf("\nAccount: #%d (%s)\n", b.AccountNumber, b.HolderName)
		fmt.Println("\n1. Deposit  2. Withdraw  3. Balance  4. Transaction history  0. Back")
		var choice int
		fmt.Print("> ")
		fmt.Scan(&choice)

		switch choice {
		case 1:
			var amount float64
			fmt.Print("Amount to deposit: ")
			fmt.Scan(&amount)

			if err := b.Deposit(amount); err != nil {
				fmt.Println("Error: ", err)
			} else {
				fmt.Println("Deposit succesful")
			}
		case 2:
			var amount float64
			fmt.Print("Amount to withdraw: ")
			fmt.Scan(&amount)

			if err := b.Withdraw(amount); err != nil {
				fmt.Println("Error: ", err)
			} else {
				fmt.Println("Withdraw succesful.")
			}
		case 3:
			fmt.Printf("Current balance: %.2f\n", b.GetBalance())
		case 4:
			b.PrintTransaction()
		case 0:
			return
		default:
			fmt.Println("Wrong option.")
		}
	}
}
