package main

import "fmt"

// hasQuorum requiere mas de la mitad de los miembros para formar una mayoria.
func hasQuorum(acknowledgements, members int) bool {
	return members > 0 && acknowledgements >= members/2+1 && acknowledgements <= members
}

// main muestra los umbrales de mayoria para dos grupos pequenos.
func main() {
	fmt.Println("3 of 5:", hasQuorum(3, 5))
	fmt.Println("2 of 5:", hasQuorum(2, 5))
}
