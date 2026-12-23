// ES: Pruebas unitarias parametrizadas para la funcion de verificacion de quorum por mayoria.
// EN: Table-driven unit tests for the majority quorum verification function.
package main

import "testing"

// ES: TestHasQuorum comprueba casos de mayoria alcanzada, minoria, grupo vacio y exceso invalido de votos.
// EN: TestHasQuorum verifies majority reached, minority, empty group, and invalid excess acknowledgement cases.
func TestHasQuorum(t *testing.T) {
	tests := []struct {
		name string
		acks int
		n    int
		want bool
	}{
		{name: "majority", acks: 3, n: 5, want: true},
		{name: "minority", acks: 2, n: 5, want: false},
		{name: "empty group", acks: 0, n: 0, want: false},
		{name: "too many acknowledgements", acks: 6, n: 5, want: false},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := hasQuorum(test.acks, test.n); got != test.want {
				t.Errorf("hasQuorum(%d, %d) = %t, want %t", test.acks, test.n, got, test.want)
			}
		})
	}
}
