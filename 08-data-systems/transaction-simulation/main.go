// ES: Paquete main que simula una transferencia atomica todo-o-nada validando precondiciones antes de mutar saldos.
// EN: Package main simulating an all-or-nothing atomic transfer by validating preconditions before mutating balances.
package main

import (
	"errors"
	"fmt"
)

var (
	// ES: ErrInvalidTransfer indica que el monto solicitado no es estrictamente positivo.
	// EN: ErrInvalidTransfer indicates that the requested transfer amount is not strictly positive.
	ErrInvalidTransfer = errors.New("transfer amount must be positive")
	// ES: ErrAccountNotFound indica que la cuenta de origen o destino no existe.
	// EN: ErrAccountNotFound indicates that either the source or destination account does not exist.
	ErrAccountNotFound = errors.New("account not found")
	// ES: ErrInsufficientFunds indica que la cuenta de origen carece de saldo suficiente.
	// EN: ErrInsufficientFunds indicates that the source account lacks sufficient balance.
	ErrInsufficientFunds = errors.New("insufficient funds")
)

// ES: transfer valida todas las invariantes de negocio antes de aplicar el debito y credito juntos.
// EN: transfer validates all business invariants before applying both the debit and credit together.
func transfer(balances map[string]int, from, to string, amount int) error {
	// ES: Comprobamos monto positivo, existencia de ambas cuentas y fondos disponibles sin mutar nada aun.
	// EN: Check positive amount, existence of both accounts, and available funds without mutating anything yet.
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

	// ES: Aplicamos las dos mutaciones juntas garantizando conservacion del saldo total.
	// EN: Apply both mutations together ensuring total balance conservation.
	balances[from] -= amount
	balances[to] += amount
	return nil
}

// ES: main ejecuta una transferencia exitosa seguida de otra rechazada que preserva los saldos intactos.
// EN: main executes a successful transfer followed by a rejected one that leaves balances untouched.
func main() {
	// ES: Ejecutamos un commit valido de 30 unidades y luego intentamos un sobregiro de 1000.
	// EN: Execute a valid 30-unit commit and then attempt an overdraft of 1000.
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
