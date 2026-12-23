// ES: Pruebas unitarias de valor cero en enumeraciones, receptores nil y encapsulacion con struct embedding.
// EN: Unit tests for enum zero values, nil receivers, and encapsulation with struct embedding.
package main

import "testing"

// ES: TestRoleZeroValueIsUnknown verifica que un Role no inicializado no otorgue permisos por accidente.
// EN: TestRoleZeroValueIsUnknown verifies that an uninitialized Role does not accidentally grant permissions.
func TestRoleZeroValueIsUnknown(t *testing.T) {
	var defaultRole Role
	if defaultRole != RoleUnknown || defaultRole.String() != "unknown" {
		t.Fatalf("zero Role = %v (%q), want RoleUnknown", defaultRole, defaultRole.String())
	}
	if RoleEditor.String() != "editor" || Role(99).String() != "unknown" {
		t.Fatal("unexpected Role.String() mapping")
	}
}

// ES: TestNilReceiverOnIntNode comprueba que un puntero nil puede invocar metodos con guarda explicita.
// EN: TestNilReceiverOnIntNode verifies that a nil pointer can invoke methods guarded for nil receivers.
func TestNilReceiverOnIntNode(t *testing.T) {
	// ES: Un arbol vacio representado por nil debe sumar 0 sin provocar panic.
	// EN: An empty tree represented by nil must sum to 0 without panicking.
	var emptyTree *IntNode
	if got := emptyTree.Sum(); got != 0 {
		t.Fatalf("nil IntNode.Sum() = %d, want 0", got)
	}

	// ES: Un arbol poblado suma recursivamente sus hijos e ignora punteros nil en las hojas.
	// EN: A populated tree recursively sums its children while ignoring nil leaf pointers.
	root := &IntNode{
		Value: 10,
		Left:  &IntNode{Value: 4},
		Right: &IntNode{Value: 6},
	}
	if got := root.Sum(); got != 20 {
		t.Fatalf("root.Sum() = %d, want 20", got)
	}
}

// ES: TestEmbeddingPromotesIntentionalMethodsWhileEncapsulatingMutex verifica composicion limpia en SafeVault.
// EN: TestEmbeddingPromotesIntentionalMethodsWhileEncapsulatingMutex verifies clean composition on SafeVault.
func TestEmbeddingPromotesIntentionalMethodsWhileEncapsulatingMutex(t *testing.T) {
	// ES: Comprobamos el metodo promovido Attribution() junto con las operaciones Put y Get encapsuladas.
	// EN: Verify the promoted Attribution() method alongside the encapsulated Put and Get operations.
	vault := NewSafeVault("ken")
	if got := vault.Attribution(); got != "by:ken" {
		t.Fatalf("promoted Attribution() = %q, want %q", got, "by:ken")
	}
	vault.Put("token", "secret")
	if got, ok := vault.Get("token"); !ok || got != "secret" {
		t.Fatalf("Get(token) = (%q, %t), want (\"secret\", true)", got, ok)
	}
}
