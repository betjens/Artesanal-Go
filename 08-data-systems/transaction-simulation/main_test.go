package main

import (
	"errors"
	"testing"
)

// TestTransferCommitsBothBalances comprueba que una transferencia modifica ambas cuentas.
func TestTransferCommitsBothBalances(t *testing.T) {
	balances := map[string]int{"alice": 100, "bob": 20}
	if err := transfer(balances, "alice", "bob", 30); err != nil {
		t.Fatalf("transfer returned error: %v", err)
	}
	if balances["alice"] != 70 || balances["bob"] != 50 {
		t.Fatalf("balances after transfer = %v, want alice=70 bob=50", balances)
	}
}

// TestTransferFailureLeavesBalancesUnchanged comprueba el rechazo sin mutaciones parciales.
func TestTransferFailureLeavesBalancesUnchanged(t *testing.T) {
	balances := map[string]int{"alice": 10, "bob": 20}
	if err := transfer(balances, "alice", "bob", 30); !errors.Is(err, ErrInsufficientFunds) {
		t.Fatalf("transfer error = %v, want %v", err, ErrInsufficientFunds)
	}
	if balances["alice"] != 10 || balances["bob"] != 20 {
		t.Fatalf("balances changed after rejected transfer: %v", balances)
	}
}

// TestTransferRejectsInvalidAmount comprueba que cero no produce una operacion vacia valida.
func TestTransferRejectsInvalidAmount(t *testing.T) {
	balances := map[string]int{"alice": 10, "bob": 20}
	if err := transfer(balances, "alice", "bob", 0); !errors.Is(err, ErrInvalidTransfer) {
		t.Fatalf("transfer error = %v, want %v", err, ErrInvalidTransfer)
	}
}
