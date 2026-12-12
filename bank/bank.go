package bank

import (
	"bufio"
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"
)

// Transaction records a single successful bank account operation.
type Transaction struct {
	Type         string
	Amount       float64
	BalanceAfter float64
	Timestamp    time.Time
}

// String formats a transaction for display.
func (t Transaction) String() string {
	return fmt.Sprintf("[%s] %-10s $%8.2f | Balance: $%8.2f",
		t.Timestamp.Format("2006-01-02 15:04:05"), t.Type, t.Amount, t.BalanceAfter)
}

// BankAccount represents a customer's bank account and its successful transactions.
type BankAccount struct {
	AccountNumber string
	HolderName    string
	Balance       float64
	Transactions  []Transaction
}

// NewBankAccount creates a new BankAccount with validated initial fields.
func NewBankAccount(accountNumber, holderName string, initialBalance float64) (*BankAccount, error) {
	accountNumber = strings.TrimSpace(accountNumber)
	holderName = strings.TrimSpace(holderName)

	if accountNumber == "" {
		return nil, errors.New("account number cannot be empty")
	}
	if holderName == "" {
		return nil, errors.New("holder name cannot be empty")
	}
	if math.IsNaN(initialBalance) || math.IsInf(initialBalance, 0) || initialBalance < 0 {
		return nil, errors.New("initial balance cannot be negative or invalid")
	}

	account := &BankAccount{
		AccountNumber: accountNumber,
		HolderName:    holderName,
		Balance:       initialBalance,
		Transactions:  make([]Transaction, 0),
	}

	if initialBalance > 0 {
		account.Transactions = append(account.Transactions, Transaction{
			Type:         "Deposit",
			Amount:       initialBalance,
			BalanceAfter: initialBalance,
			Timestamp:    time.Now(),
		})
	}

	return account, nil
}

// Deposit adds a positive amount to the account balance and records the transaction.
func (a *BankAccount) Deposit(amount float64) error {
	if math.IsNaN(amount) || math.IsInf(amount, 0) || amount <= 0 {
		return errors.New("deposit amount must be greater than 0")
	}

	a.Balance += amount
	a.Transactions = append(a.Transactions, Transaction{
		Type:         "Deposit",
		Amount:       amount,
		BalanceAfter: a.Balance,
		Timestamp:    time.Now(),
	})
	return nil
}

// Withdraw subtracts a positive amount if sufficient funds are available and records the transaction.
func (a *BankAccount) Withdraw(amount float64) error {
	if math.IsNaN(amount) || math.IsInf(amount, 0) || amount <= 0 {
		return errors.New("withdrawal amount must be greater than 0")
	}
	if amount > a.Balance {
		return fmt.Errorf("insufficient funds: available balance is $%.2f, requested $%.2f", a.Balance, amount)
	}

	a.Balance -= amount
	a.Transactions = append(a.Transactions, Transaction{
		Type:         "Withdraw",
		Amount:       amount,
		BalanceAfter: a.Balance,
		Timestamp:    time.Now(),
	})
	return nil
}

// GetBalance returns the current balance of the account.
func (a *BankAccount) GetBalance() float64 {
	return a.Balance
}

// GetTransactions returns a copy of all successful transactions.
func (a *BankAccount) GetTransactions() []Transaction {
	history := make([]Transaction, len(a.Transactions))
	copy(history, a.Transactions)
	return history
}

// RunMenu runs the interactive bank account menu.
func RunMenu(account *BankAccount, scanner *bufio.Scanner) {
	if account == nil {
		var err error
		account, err = NewBankAccount("ACC-1001", "Student User", 0)
		if err != nil {
			fmt.Printf("Error creating account: %v\n", err)
			return
		}
	}

	for {
		fmt.Printf("\n--- Bank Menu (%s - %s) ---\n", account.AccountNumber, account.HolderName)
		fmt.Println("1. Deposit")
		fmt.Println("2. Withdraw")
		fmt.Println("3. Check balance")
		fmt.Println("4. Transaction history")
		fmt.Println("0. Back")
		fmt.Print("Choose an option: ")

		if !scanner.Scan() {
			return
		}
		choice := strings.TrimSpace(scanner.Text())

		switch choice {
		case "1":
			fmt.Print("Enter deposit amount: ")
			if !scanner.Scan() {
				return
			}
			amount, err := parseAmount(scanner.Text())
			if err != nil {
				fmt.Printf("Error: %v\n", err)
				continue
			}
			if err := account.Deposit(amount); err != nil {
				fmt.Printf("Error: %v\n", err)
			} else {
				fmt.Printf("Deposited $%.2f. New balance: $%.2f\n", amount, account.GetBalance())
			}

		case "2":
			fmt.Print("Enter withdrawal amount: ")
			if !scanner.Scan() {
				return
			}
			amount, err := parseAmount(scanner.Text())
			if err != nil {
				fmt.Printf("Error: %v\n", err)
				continue
			}
			if err := account.Withdraw(amount); err != nil {
				fmt.Printf("Error: %v\n", err)
			} else {
				fmt.Printf("Withdrew $%.2f. New balance: $%.2f\n", amount, account.GetBalance())
			}

		case "3":
			fmt.Printf("Current balance: $%.2f\n", account.GetBalance())

		case "4":
			history := account.GetTransactions()
			if len(history) == 0 {
				fmt.Println("No transactions recorded yet.")
				continue
			}
			fmt.Println("\nTransaction History:")
			for i, tx := range history {
				fmt.Printf("  %d. %s\n", i+1, tx.String())
			}

		case "0":
			return

		default:
			fmt.Println("Invalid option. Please choose 1, 2, 3, 4, or 0.")
		}
	}
}

func parseAmount(input string) (float64, error) {
	trimmed := strings.TrimSpace(input)
	if trimmed == "" {
		return 0, errors.New("amount cannot be empty")
	}
	amount, err := strconv.ParseFloat(trimmed, 64)
	if err != nil {
		return 0, fmt.Errorf("invalid amount %q: please enter a valid number", trimmed)
	}
	return amount, nil
}
