package main

import (
	"fmt"
	"sync"
)

// Role demuestra una enumeracion con iota cuyo valor cero es explicitamente invalido/desconocido.
type Role int

const (
	RoleUnknown Role = iota
	RoleReader
	RoleEditor
	RoleAdmin
)

// String traduce el valor de Role a su etiqueta textual segura.
func (role Role) String() string {
	switch role {
	case RoleReader:
		return "reader"
	case RoleEditor:
		return "editor"
	case RoleAdmin:
		return "admin"
	default:
		return "unknown"
	}
}

// IntNode representa un nodo de arbol binario cuyos metodos de lectura aceptan receptores nil.
type IntNode struct {
	Value int
	Left  *IntNode
	Right *IntNode
}

// Sum calcula la suma del subarbol; un receptor `*IntNode == nil` es valido y retorna 0 limpiamente.
func (node *IntNode) Sum() int {
	if node == nil {
		return 0
	}
	return node.Value + node.Left.Sum() + node.Right.Sum()
}

// AuditMeta agrupa metadatos reutilizables mediante composicion (struct embedding).
type AuditMeta struct {
	Author string
}

// Attribution es promovido automaticamente a cualquier struct que embeba AuditMeta.
func (meta AuditMeta) Attribution() string {
	if meta.Author == "" {
		return "anonymous"
	}
	return "by:" + meta.Author
}

// SafeVault embebe AuditMeta deliberadamente (forma parte de su contrato publico),
// pero mantiene `mu sync.Mutex` como campo privado con nombre para NO exponer Lock()/Unlock() en su API.
type SafeVault struct {
	AuditMeta
	mu      sync.Mutex
	entries map[string]string
}

// NewSafeVault construye un almacen con autor y mapa inicializado.
func NewSafeVault(author string) *SafeVault {
	return &SafeVault{
		AuditMeta: AuditMeta{Author: author},
		entries:   make(map[string]string),
	}
}

// Put guarda un par clave-valor protegiendo el mapa con el mutex encapsulado.
func (vault *SafeVault) Put(key, value string) {
	vault.mu.Lock()
	defer vault.mu.Unlock()
	vault.entries[key] = value
}

// Get recupera el valor asociado a la clave de forma segura para concurrencia.
func (vault *SafeVault) Get(key string) (string, bool) {
	vault.mu.Lock()
	defer vault.mu.Unlock()
	val, ok := vault.entries[key]
	return val, ok
}

func main() {
	tree := &IntNode{
		Value: 10,
		Left:  &IntNode{Value: 5},
	}
	vault := NewSafeVault("ada")
	vault.Put("mode", RoleAdmin.String())
	mode, _ := vault.Get("mode")
	fmt.Printf("tree-sum=%d role=%s attribution=%s\n", tree.Sum(), mode, vault.Attribution())
}
