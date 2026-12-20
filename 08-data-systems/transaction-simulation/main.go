package main

import (
	"errors"
	"fmt"
)

var (
	// ErrInvalidTransfer indica un monto que no se puede transferir.
	ErrInvalidTransfer = errors.New("transfer amount must be positive")
	// ErrAccountNotFound indica que una de las cuentas no existe.
	ErrAccountNotFound = errors.New("account not found")
	// ErrInsufficientFunds indica que la cuenta de origen no cubre el monto.
	ErrInsufficientFunds = errors.New("insufficient funds")
)

// transfer valida todos los requisitos antes de cambiar cualquiera de los saldos.
func transfer(balances map[string]int, from, to string, amount int) error {
	if amount <= 0 {
		return ErrInvalidTransfer
	}
	fromBalance, fromFound := balances[from]
	_, toFound := balances[to]
	if !fromFound || !toFound {
		return ErrAccountNotFound
	}
	if fromBalance < amount {
		return ErrInsufficientFunds
	}

	balances[from] -= amount
	balances[to] += amount
	return nil
}

// main muestra un commit exitoso y un intento rechazado antes de mutar datos.
func main() {
	balances := map[string]int{"alice": 100, "bob": 20}
	if err := transfer(balances, "alice", "bob", 30); err != nil {
		fmt.Println("transfer failed:", err)
		return
	}
	fmt.Printf("balances: alice=%d bob=%d\n", balances["alice"], balances["bob"])

	if err := transfer(balances, "alice", "bob", 1000); err != nil {
		fmt.Println("rollback: balances unchanged")
	}
}
