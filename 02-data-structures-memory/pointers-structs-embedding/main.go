// ES: Diseno con punteros, receptores nil seguros, enumeraciones con valor cero seguro y struct embedding.
// EN: Design with pointers, safe nil receivers, safe zero-value enums, and struct embedding.
package main

import (
	"fmt"
	"sync"
)

// ES: Role demuestra una enumeracion con iota cuyo valor cero es explicitamente desconocido.
// EN: Role demonstrates an iota enumeration whose zero value is explicitly unknown.
type Role int

// ES: Valores validos de Role comenzando con RoleUnknown en el valor cero por seguridad.
// EN: Valid Role values starting with RoleUnknown at the zero value for safety.
const (
	// ES: RoleUnknown representa un rol no asignado o no inicializado.
	// EN: RoleUnknown represents an unassigned or uninitialized role.
	RoleUnknown Role = iota
	// ES: RoleReader otorga permisos de solo lectura.
	// EN: RoleReader grants read-only permissions.
	RoleReader
	// ES: RoleEditor permite modificar recursos existentes.
	// EN: RoleEditor permits modifying existing resources.
	RoleEditor
	// ES: RoleAdmin habilita operaciones administrativas completas.
	// EN: RoleAdmin enables full administrative operations.
	RoleAdmin
)

// ES: String traduce el valor de Role a su etiqueta textual segura.
// EN: String translates a Role value into its safe textual label.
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

// ES: IntNode representa un nodo de arbol binario cuyos metodos de lectura aceptan receptores nil.
// EN: IntNode represents a binary tree node whose read methods accept nil receivers.
type IntNode struct {
	// ES: Value almacena el entero contenido en este nodo.
	// EN: Value stores the integer held by this node.
	Value int
	// ES: Left apunta al subarbol izquierdo o nil si no existe.
	// EN: Left points to the left subtree or nil if absent.
	Left *IntNode
	// ES: Right apunta al subarbol derecho o nil si no existe.
	// EN: Right points to the right subtree or nil if absent.
	Right *IntNode
}

// ES: Sum calcula la suma del subarbol; un receptor nil es valido y retorna 0 limpiamente.
// EN: Sum computes the subtree sum; a nil receiver is valid and cleanly returns 0.
func (node *IntNode) Sum() int {
	if node == nil {
		return 0
	}
	return node.Value + node.Left.Sum() + node.Right.Sum()
}

// ES: AuditMeta agrupa metadatos reutilizables mediante composicion (struct embedding).
// EN: AuditMeta groups reusable metadata via composition (struct embedding).
type AuditMeta struct {
	// ES: Author registra el identificador del creador del recurso.
	// EN: Author records the identifier of the resource creator.
	Author string
}

// ES: Attribution es promovido automaticamente a cualquier struct que embeba AuditMeta.
// EN: Attribution is automatically promoted to any struct that embeds AuditMeta.
func (meta AuditMeta) Attribution() string {
	if meta.Author == "" {
		return "anonymous"
	}
	return "by:" + meta.Author
}

// ES: SafeVault embebe AuditMeta en su contrato publico pero encapsula sync.Mutex en un campo privado con nombre.
// EN: SafeVault embeds AuditMeta in its public contract while encapsulating sync.Mutex in a named private field.
type SafeVault struct {
	AuditMeta
	// ES: mu protege entries sin exponer Lock ni Unlock en la API publica de SafeVault.
	// EN: mu guards entries without exposing Lock or Unlock on SafeVault's public API.
	mu sync.Mutex
	// ES: entries almacena los pares clave-valor protegidos por mu.
	// EN: entries stores the key-value pairs protected by mu.
	entries map[string]string
}

// ES: NewSafeVault construye un almacen concurrente con autor y mapa inicializado.
// EN: NewSafeVault constructs a concurrent vault with an author and an initialized map.
func NewSafeVault(author string) *SafeVault {
	return &SafeVault{
		AuditMeta: AuditMeta{Author: author},
		entries:   make(map[string]string),
	}
}

// ES: Put guarda un par clave-valor protegiendo el mapa con el mutex encapsulado.
// EN: Put stores a key-value pair while protecting the map with the encapsulated mutex.
func (vault *SafeVault) Put(key, value string) {
	vault.mu.Lock()
	defer vault.mu.Unlock()
	vault.entries[key] = value
}

// ES: Get recupera el valor asociado a la clave de forma segura para concurrencia.
// EN: Get retrieves the value associated with key in a concurrency-safe manner.
func (vault *SafeVault) Get(key string) (string, bool) {
	// ES: Adquirimos el cerrojo durante la lectura del mapa y garantizamos su liberacion con defer.
	// EN: Acquire the lock while reading the map and guarantee release via defer.
	vault.mu.Lock()
	defer vault.mu.Unlock()
	val, ok := vault.entries[key]
	return val, ok
}

// ES: main demuestra receptores nil en arboles, enumeraciones seguras y metodos promovidos por embedding.
// EN: main demonstrates nil receivers on trees, safe enums, and methods promoted via embedding.
func main() {
	// ES: Construimos un arbol con subarbol derecho nil y un SafeVault con metadatos embebidos.
	// EN: Build a tree with a nil right subtree and a SafeVault with embedded metadata.
	tree := &IntNode{
		Value: 10,
		Left:  &IntNode{Value: 5},
	}
	vault := NewSafeVault("ada")
	vault.Put("mode", RoleAdmin.String())
	mode, _ := vault.Get("mode")
	fmt.Printf("tree-sum=%d role=%s attribution=%s\n", tree.Sum(), mode, vault.Attribution())
}
