// ES: Prevención de riesgos de concurrencia: orden global de cerrojos contra deadlocks, ruptura de livelock y equidad FIFO.
// EN: Concurrency hazard mitigation: global lock ordering against deadlocks, livelock symmetry breaking, and FIFO fairness.
package main

import (
	"errors"
	"fmt"
	"sync"
)

// ES: ErrInvalidTransfer señala un traspaso con cuentas nulas, monto no positivo o hacia la misma cuenta.
// EN: ErrInvalidTransfer signals a transfer involving nil accounts, non-positive amount, or identical endpoints.
var ErrInvalidTransfer = errors.New("invalid transfer")

// ES: SafeAccount modela una cuenta protegida por su propio mutex e identificada por un ID único ordenable.
// EN: SafeAccount models an account guarded by its own mutex and identified by a unique orderable ID.
type SafeAccount struct {
	ID      int
	mu      sync.Mutex
	balance int
}

// ES: TransferOrdered evita deadlocks adquiriendo siempre los cerrojos en orden ascendente de ID de cuenta.
// EN: TransferOrdered prevents deadlocks by always acquiring account locks in ascending ID order.
func TransferOrdered(from, to *SafeAccount, amount int) error {
	// ES: Valida invariantes básicas antes de adquirir cualquier cerrojo.
	// EN: Validate basic preconditions before acquiring any lock.
	if from == nil || to == nil || from.ID == to.ID || amount <= 0 {
		return ErrInvalidTransfer
	}
	first, second := from, to
	if first.ID > second.ID {
		first, second = second, first
	}

	// ES: Adquiere ambos mutexes en orden canónico para eliminar esperas circulares entre transferencias opuestas.
	// EN: Acquire both mutexes in canonical ID order to eliminate circular waits across opposing transfers.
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

// ES: Balance lee el saldo actual de la cuenta bajo exclusión mutua.
// EN: Balance reads the current account balance under mutual exclusion.
func (account *SafeAccount) Balance() int {
	account.mu.Lock()
	defer account.mu.Unlock()
	return account.balance
}

// ES: SimulateHallwayLivelock demuestra un livelock determinista donde dos actores simétricos nunca logran cruzarse.
// EN: SimulateHallwayLivelock demonstrates a deterministic livelock where two symmetric actors never pass each other.
func SimulateHallwayLivelock(maxSteps int) (crossed bool, steps int) {
	leftSideA, leftSideB := true, true
	for step := 1; step <= maxSteps; step++ {
		if leftSideA != leftSideB {
			return true, step
		}
		// ES: Ambos reaccionan con la misma regla simétrica y siguen bloqueándose mutuamente sin avanzar.
		// EN: Both react with the exact same symmetric rule and keep blocking each other without making progress.
		leftSideA = !leftSideA
		leftSideB = !leftSideB
	}
	return false, maxSteps
}

// ES: SimulateHallwayAsymmetric rompe el livelock asignando prioridad fija asimétrica entre ambos actores.
// EN: SimulateHallwayAsymmetric breaks the livelock by assigning fixed asymmetric priority between the two actors.
func SimulateHallwayAsymmetric(maxSteps int) (crossed bool, steps int) {
	leftSideA, leftSideB := true, true
	for step := 1; step <= maxSteps; step++ {
		if leftSideA != leftSideB {
			return true, step
		}
		// ES: Solo el actor de menor prioridad cambia de carril, rompiendo la simetría en un solo paso.
		// EN: Only the lower-priority actor switches lanes, breaking symmetry in a single step.
		leftSideB = !leftSideB
	}
	return leftSideA != leftSideB, maxSteps
}

// ES: FairTicketScheduler reparte turnos mediante una cola FIFO acotada para evitar inanición de actores.
// EN: FairTicketScheduler grants turns through a bounded FIFO channel queue to prevent actor starvation.
func FairTicketScheduler(requests []string) map[string]int {
	served := make(map[string]int)
	queue := make(chan string, len(requests))
	// ES: Encola todas las solicitudes en orden de llegada y cierra el canal para drenarlo secuencialmente.
	// EN: Enqueue all requests in arrival order and close the channel for sequential draining.
	for _, actor := range requests {
		queue <- actor
	}
	close(queue)

	for actor := range queue {
		served[actor]++
	}
	return served
}

// ES: main ejecuta transferencias cruzadas seguras y compara el escenario de livelock frente a su resolución asimétrica.
// EN: main runs safe opposing transfers and compares the livelock scenario against asymmetric resolution.
func main() {
	a := &SafeAccount{ID: 1, balance: 100}
	b := &SafeAccount{ID: 2, balance: 100}
	// ES: Aplica dos transferencias en sentidos opuestos y evalúa la simulación del pasillo.
	// EN: Perform two transfers in opposite directions and evaluate the hallway simulation.
	_ = TransferOrdered(a, b, 30)
	_ = TransferOrdered(b, a, 10)
	livelockOK, _ := SimulateHallwayLivelock(4)
	resolvedOK, steps := SimulateHallwayAsymmetric(4)
	fmt.Printf("balances=(%d,%d) livelock-crossed=%t asymmetric-crossed=%t(step=%d)\n",
		a.Balance(), b.Balance(), livelockOK, resolvedOK, steps)
}
