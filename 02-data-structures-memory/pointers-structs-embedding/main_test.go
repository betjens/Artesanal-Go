package main

import "testing"

// TestRoleZeroValueIsUnknown verifica que un Role no inicializado no otorgue permisos por accidente.
func TestRoleZeroValueIsUnknown(t *testing.T) {
	var defaultRole Role
	if defaultRole != RoleUnknown || defaultRole.String() != "unknown" {
		t.Fatalf("zero Role = %v (%q), want RoleUnknown", defaultRole, defaultRole.String())
	}
	if RoleEditor.String() != "editor" || Role(99).String() != "unknown" {
		t.Fatal("unexpected Role.String() mapping")
	}
}

// TestNilReceiverOnIntNode comprueba que un puntero nil puede invocar metodos con guarda explicita.
func TestNilReceiverOnIntNode(t *testing.T) {
	var emptyTree *IntNode
	if got := emptyTree.Sum(); got != 0 {
		t.Fatalf("nil IntNode.Sum() = %d, want 0", got)
	}

	root := &IntNode{
		Value: 10,
		Left:  &IntNode{Value: 4},
		Right: &IntNode{Value: 6},
	}
	if got := root.Sum(); got != 20 {
		t.Fatalf("root.Sum() = %d, want 20", got)
	}
}

// TestEmbeddingPromotesIntentionalMethodsWhileEncapsulatingMutex verifica composicion limpia.
func TestEmbeddingPromotesIntentionalMethodsWhileEncapsulatingMutex(t *testing.T) {
	vault := NewSafeVault("ken")
	if got := vault.Attribution(); got != "by:ken" {
		t.Fatalf("promoted Attribution() = %q, want %q", got, "by:ken")
	}
	vault.Put("token", "secret")
	if got, ok := vault.Get("token"); !ok || got != "secret" {
		t.Fatalf("Get(token) = (%q, %t), want (\"secret\", true)", got, ok)
	}
}
