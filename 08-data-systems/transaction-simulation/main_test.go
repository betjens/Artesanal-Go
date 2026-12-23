// ES: Pruebas unitarias de atomicidad todo-o-nada y validacion de errores en transferencias de saldo.
// EN: Unit tests for all-or-nothing atomicity and error validation in balance transfers.
package main

import (
	"errors"
	"testing"
)

// ES: TestTransferCommitsBothBalances comprueba que una transferencia valida actualiza origen y destino.
// EN: TestTransferCommitsBothBalances verifies that a valid transfer updates both source and destination.
func TestTransferCommitsBothBalances(t *testing.T) {
	balances := map[string]int{"alice": 100, "bob": 20}
	if err := transfer(balances, "alice", "bob", 30); err != nil {
		t.Fatalf("transfer returned error: %v", err)
	}
	if balances["alice"] != 70 || balances["bob"] != 50 {
		t.Fatalf("balances after transfer = %v, want alice=70 bob=50", balances)
	}
}

// ES: TestTransferFailureLeavesBalancesUnchanged comprueba que un fallo por fondos insuficientes no deja mutaciones parciales.
// EN: TestTransferFailureLeavesBalancesUnchanged verifies that an insufficient-funds failure leaves no partial mutations.
func TestTransferFailureLeavesBalancesUnchanged(t *testing.T) {
	balances := map[string]int{"alice": 10, "bob": 20}
	if err := transfer(balances, "alice", "bob", 30); !errors.Is(err, ErrInsufficientFunds) {
		t.Fatalf("transfer error = %v, want %v", err, ErrInsufficientFunds)
	}
	if balances["alice"] != 10 || balances["bob"] != 20 {
		t.Fatalf("balances changed after rejected transfer: %v", balances)
	}
}

// ES: TestTransferRejectsInvalidAmount comprueba que un monto cero es rechazado como transferencia invalida.
// EN: TestTransferRejectsInvalidAmount verifies that a zero amount is rejected as an invalid transfer.
func TestTransferRejectsInvalidAmount(t *testing.T) {
	balances := map[string]int{"alice": 10, "bob": 20}
	if err := transfer(balances, "alice", "bob", 0); !errors.Is(err, ErrInvalidTransfer) {
		t.Fatalf("transfer error = %v, want %v", err, ErrInvalidTransfer)
	}
}
