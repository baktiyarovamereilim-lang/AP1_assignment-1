package bank

import (
	"math"
	"testing"
)

func TestBankAccountDepositWithdrawAndHistory(t *testing.T) {
	acc, err := NewBankAccount("ACC-1001", "Alice", 0)
	if err != nil {
		t.Fatalf("NewBankAccount failed: %v", err)
	}

	if acc.GetBalance() != 0 {
		t.Fatalf("expected balance 0, got %.2f", acc.GetBalance())
	}
	if len(acc.GetTransactions()) != 0 {
		t.Fatalf("expected 0 transactions, got %d", len(acc.GetTransactions()))
	}

	// Valid deposit
	if err := acc.Deposit(500); err != nil {
		t.Fatalf("Deposit failed: %v", err)
	}
	if acc.GetBalance() != 500 {
		t.Fatalf("expected balance 500, got %.2f", acc.GetBalance())
	}

	// Valid withdrawal
	if err := acc.Withdraw(150.50); err != nil {
		t.Fatalf("Withdraw failed: %v", err)
	}
	if math.Abs(acc.GetBalance()-349.50) > 1e-6 {
		t.Fatalf("expected balance 349.50, got %.2f", acc.GetBalance())
	}

	// Failed operations must NOT be recorded in transaction history
	if err := acc.Deposit(0); err == nil {
		t.Error("expected error for zero deposit")
	}
	if err := acc.Deposit(-50); err == nil {
		t.Error("expected error for negative deposit")
	}
	if err := acc.Deposit(math.NaN()); err == nil {
		t.Error("expected error for NaN deposit")
	}
	if err := acc.Deposit(math.Inf(1)); err == nil {
		t.Error("expected error for +Inf deposit")
	}
	if err := acc.Deposit(math.Inf(-1)); err == nil {
		t.Error("expected error for -Inf deposit")
	}
	if err := acc.Withdraw(0); err == nil {
		t.Error("expected error for zero withdrawal")
	}
	if err := acc.Withdraw(-10); err == nil {
		t.Error("expected error for negative withdrawal")
	}
	if err := acc.Withdraw(math.NaN()); err == nil {
		t.Error("expected error for NaN withdrawal")
	}
	if err := acc.Withdraw(math.Inf(1)); err == nil {
		t.Error("expected error for +Inf withdrawal")
	}
	if err := acc.Withdraw(1000); err == nil {
		t.Error("expected error for insufficient funds")
	}

	// Balance should remain unchanged and only 2 successful transactions recorded
	if math.Abs(acc.GetBalance()-349.50) > 1e-6 {
		t.Fatalf("expected balance 349.50 after failed ops, got %.2f", acc.GetBalance())
	}
	txs := acc.GetTransactions()
	if len(txs) != 2 {
		t.Fatalf("expected exactly 2 successful transactions, got %d", len(txs))
	}
	if txs[0].Type != "Deposit" || txs[1].Type != "Withdraw" {
		t.Errorf("unexpected transaction types: %+v", txs)
	}

	// Modifying the returned slice must not mutate the account's history
	txs[0].Amount = 999999
	if acc.GetTransactions()[0].Amount != 500 {
		t.Errorf("expected defensive copy from GetTransactions, got mutated amount %.2f",
			acc.GetTransactions()[0].Amount)
	}

	// Withdrawing exact remaining balance should succeed
	if err := acc.Withdraw(349.50); err != nil {
		t.Fatalf("exact balance withdrawal failed: %v", err)
	}
	if math.Abs(acc.GetBalance()) > 1e-6 {
		t.Fatalf("expected balance 0, got %.2f", acc.GetBalance())
	}
	if len(acc.GetTransactions()) != 3 {
		t.Fatalf("expected 3 transactions, got %d", len(acc.GetTransactions()))
	}
}

func TestNewBankAccountValidation(t *testing.T) {
	if _, err := NewBankAccount("", "Alice", 100); err == nil {
		t.Error("expected error for empty account number")
	}
	if _, err := NewBankAccount("ACC-1", "", 100); err == nil {
		t.Error("expected error for empty holder name")
	}
	if _, err := NewBankAccount("ACC-1", "Alice", -1); err == nil {
		t.Error("expected error for negative initial balance")
	}
	if _, err := NewBankAccount("ACC-1", "Alice", math.NaN()); err == nil {
		t.Error("expected error for NaN initial balance")
	}
	if _, err := NewBankAccount("ACC-1", "Alice", math.Inf(1)); err == nil {
		t.Error("expected error for +Inf initial balance")
	}

	acc, err := NewBankAccount("ACC-2", "Bob", 250)
	if err != nil {
		t.Fatalf("unexpected error for positive initial balance: %v", err)
	}
	if acc.GetBalance() != 250 || len(acc.GetTransactions()) != 1 {
		t.Errorf("expected balance 250 and 1 initial transaction, got %.2f and %d",
			acc.GetBalance(), len(acc.GetTransactions()))
	}
}
