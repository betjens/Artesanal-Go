// ES: Paquete main que evalua el calculo de mayoria estricta (quorum) en sistemas distribuidos replicados.
// EN: Package main evaluating strict majority (quorum) thresholds in replicated distributed systems.
package main

import "fmt"

// ES: hasQuorum verifica que las confirmaciones superen estrictamente la mitad del grupo sin exceder el total de miembros.
// EN: hasQuorum checks that acknowledgements strictly exceed half the group without exceeding total membership.
func hasQuorum(acknowledgements, members int) bool {
	return members > 0 && acknowledgements >= members/2+1 && acknowledgements <= members
}

// ES: main muestra evaluaciones de mayoria y minoria para un cluster de 5 nodos.
// EN: main prints majority and minority evaluations for a 5-node cluster.
func main() {
	fmt.Println("3 of 5:", hasQuorum(3, 5))
	fmt.Println("2 of 5:", hasQuorum(2, 5))
}
