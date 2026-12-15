package bank

import (
	"bufio"
	"fmt"
	"strconv"
	"strings"
)

type Transaction struct {
	Type   string
	Amount float64
}

type BankAccount struct {
	AccountNumber string
	HolderName    string
	Balance       float64
	Transactions  []Transaction
}

func NewBankAccount(number, holder string) *BankAccount {
	return &BankAccount{
		AccountNumber: number,
		HolderName:    holder,
		Balance:       0,
		Transactions:  make([]Transaction, 0),
	}
}

func (a *BankAccount) Deposit(amount float64) error {
	if amount <= 0 {
		return fmt.Errorf("deposit amount must be greater than zero")
	}
	a.Balance += amount
	a.Transactions = append(a.Transactions, Transaction{
		Type:   "deposit",
		Amount: amount,
	})
	return nil
}

func (a *BankAccount) Withdraw(amount float64) error {
	if amount <= 0 {
		return fmt.Errorf("withdraw amount must be greater than zero")
	}
	if amount > a.Balance {
		return fmt.Errorf("insufficient funds: balance is %.2f", a.Balance)
	}
	a.Balance -= amount
	a.Transactions = append(a.Transactions, Transaction{
		Type:   "withdraw",
		Amount: amount,
	})
	return nil
}

func (a *BankAccount) GetBalance() float64 {
	return a.Balance
}

func readTrimmed(reader *bufio.Reader, prompt string) (string, error) {
	fmt.Print(prompt)
	line, err := reader.ReadString('\n')
	if err != nil {
		return strings.TrimSpace(line), err
	}
	return strings.TrimSpace(line), nil
}

func RunMenu(reader *bufio.Reader) {
	account := NewBankAccount("KZ001", "Yasmina")

	for {
		fmt.Println("\nBank Menu")
		fmt.Println("1. Deposit")
		fmt.Println("2. Withdraw")
		fmt.Println("3. Balance")
		fmt.Println("4. Transaction history")
		fmt.Println("0. Back")

		choice, err := readTrimmed(reader, "Choose an option: ")
		if err != nil {
			return
		}

		switch choice {
		case "1":
			raw, err := readTrimmed(reader, "Enter deposit amount: ")
			if err != nil {
				return
			}
			amount, err := strconv.ParseFloat(raw, 64)
			if err != nil {
				fmt.Println("Invalid number:", err)
				continue
			}
			if err := account.Deposit(amount); err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Deposit successful.")
			}
		case "2":
			raw, err := readTrimmed(reader, "Enter withdraw amount: ")
			if err != nil {
				return
			}
			amount, err := strconv.ParseFloat(raw, 64)
			if err != nil {
				fmt.Println("Invalid number:", err)
				continue
			}
			if err := account.Withdraw(amount); err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Withdraw successful.")
			}
		case "3":
			fmt.Printf("Current balance: %.2f\n", account.GetBalance())
		case "4":
			if len(account.Transactions) == 0 {
				fmt.Println("No transactions yet.")
			} else {
				fmt.Println("Transaction history:")
				for i, t := range account.Transactions {
					fmt.Printf("%d. %s: %.2f\n", i+1, t.Type, t.Amount)
				}
			}
		case "0":
			return
		default:
			fmt.Println("Unknown option.")
		}
	}
}
