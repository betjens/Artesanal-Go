package main

import (
	"errors"
	"fmt"
	"sync"
)

// ErrInvalidTransfer señala un traspaso invalido o sobre la misma cuenta.
var ErrInvalidTransfer = errors.New("invalid transfer")

// SafeAccount modela una cuenta protegida por su propio mutex e identificada por un ID unico ordenable.
type SafeAccount struct {
	ID      int
	mu      sync.Mutex
	balance int
}

// TransferOrdered evita deadlocks adquiriendo SIEMPRE los cerrojos en orden ascendente de ID,
// sin importar si la llamada es Transfer(A, B) o Transfer(B, A) al mismo tiempo.
func TransferOrdered(from, to *SafeAccount, amount int) error {
	if from == nil || to == nil || from.ID == to.ID || amount <= 0 {
		return ErrInvalidTransfer
	}
	first, second := from, to
	if first.ID > second.ID {
		first, second = second, first
	}

	first.mu.Lock()
	defer first.mu.Unlock()
	second.mu.Lock()
	defer second.mu.Unlock()

	if from.balance < amount {
		return errors.New("insufficient funds")
	}
	from.balance -= amount
	to.balance += amount
	return nil
}

// Balance lee el saldo actual bajo exclusion mutua.
func (account *SafeAccount) Balance() int {
	account.mu.Lock()
	defer account.mu.Unlock()
	return account.balance
}

// SimulateHallwayLivelock demuestra un livelock determinista por pasos:
// ambos actores ceden el paso hacia el mismo lado simetricamente y nunca cruzan en maxSteps.
func SimulateHallwayLivelock(maxSteps int) (crossed bool, steps int) {
	leftSideA, leftSideB := true, true
	for step := 1; step <= maxSteps; step++ {
		if leftSideA != leftSideB {
			return true, step
		}
		// Ambos reaccionan con exactamente la misma regla simetrica: siguen bloqueandose sin estar dormidos.
		leftSideA = !leftSideA
		leftSideB = !leftSideB
	}
	return false, maxSteps
}

// SimulateHallwayAsymmetric rompe el livelock asignando prioridad asimetrica por identificador de actor.
func SimulateHallwayAsymmetric(maxSteps int) (crossed bool, steps int) {
	leftSideA, leftSideB := true, true
	for step := 1; step <= maxSteps; step++ {
		if leftSideA != leftSideB {
			return true, step
		}
		// Solo el actor de menor prioridad cambia de carril, rompiendo la simetria en 1 paso.
		leftSideB = !leftSideB
	}
	return leftSideA != leftSideB, maxSteps
}

// FairTicketScheduler reparte turnos por lotes acotados mediante un canal FIFO para evitar starvation.
func FairTicketScheduler(requests []string) map[string]int {
	served := make(map[string]int)
	queue := make(chan string, len(requests))
	for _, actor := range requests {
		queue <- actor
	}
	close(queue)

	for actor := range queue {
		served[actor]++
	}
	return served
}

func main() {
	a := &SafeAccount{ID: 1, balance: 100}
	b := &SafeAccount{ID: 2, balance: 100}
	_ = TransferOrdered(a, b, 30)
	_ = TransferOrdered(b, a, 10)
	livelockOK, _ := SimulateHallwayLivelock(4)
	resolvedOK, steps := SimulateHallwayAsymmetric(4)
	fmt.Printf("balances=(%d,%d) livelock-crossed=%t asymmetric-crossed=%t(step=%d)\n",
		a.Balance(), b.Balance(), livelockOK, resolvedOK, steps)
}
