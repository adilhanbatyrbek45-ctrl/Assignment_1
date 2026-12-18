package bank

import (
	"fmt"
)

// Transaction stores information about a bank operation.
type Transaction struct {
	Type   string
	Amount float64
}

// BankAccount stores account information and transaction history.
type BankAccount struct {
	AccountNumber string
	HolderName    string
	Balance       float64
	Transactions  []Transaction
}

func (b *BankAccount) Deposit(amount float64) error {
	if amount <= 0 {
		return fmt.Errorf("amount must be greater than 0")
	}

	b.Balance += amount

	transaction := Transaction{
		Type:   "Deposit",
		Amount: amount,
	}

	b.Transactions = append(b.Transactions, transaction)

	return nil
}

func (b *BankAccount) Withdraw(amount float64) error {
	if amount <= 0 {
		return fmt.Errorf("amount must be greater than 0")
	}

	if amount > b.Balance {
		return fmt.Errorf("insufficient balance")
	}

	b.Balance -= amount

	transaction := Transaction{
		Type:   "Withdraw",
		Amount: amount,
	}

	b.Transactions = append(b.Transactions, transaction)

	return nil
}

func (b *BankAccount) GetBalance() float64 {
	return b.Balance
}

// ShowTransactions prints all operations made on the account.
func (b *BankAccount) ShowTransactions() {
	fmt.Println("\n=== Transaction History ===")

	if len(b.Transactions) == 0 {
		fmt.Println("No transactions yet.")
		return
	}

	for _, transaction := range b.Transactions {
		fmt.Printf("%s: %.2f\n", transaction.Type, transaction.Amount)
	}
}

// Run starts the bank account menu.
func Run() {
	account := BankAccount{
		AccountNumber: "123456",
		HolderName:    "Adil",
		Balance:       0,
	}

	for {
		fmt.Println("\n=== Bank Account ===")
		fmt.Println("1. Deposit")
		fmt.Println("2. Withdraw")
		fmt.Println("3. Balance")
		fmt.Println("4. Transaction History")
		fmt.Println("0. Back")
		fmt.Print("Choose: ")

		var choice int
		fmt.Scan(&choice)

		switch choice {
		case 1:
			var amount float64

			fmt.Print("Enter amount: ")
			fmt.Scan(&amount)

			err := account.Deposit(amount)

			if err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Deposit successful.")
			}

		case 2:
			var amount float64

			fmt.Print("Enter amount: ")
			fmt.Scan(&amount)

			err := account.Withdraw(amount)

			if err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Withdrawal successful.")
			}

		case 3:
			fmt.Printf("Current balance: %.2f\n", account.GetBalance())

		case 4:
			account.ShowTransactions()

		case 0:
			return

		default:
			fmt.Println("Invalid choice.")
		}
	}
}
