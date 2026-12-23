//go:build !minimal

// ES: Variante estandar del ejecutable compilada cuando no se especifica el tag minimal.
// EN: Standard variant of the executable compiled when the minimal build tag is not set.
package main

// ES: editionName identifica la compilacion predeterminada cuando no se activa el build tag minimal.
// EN: editionName identifies the default build when the minimal build tag is not active.
func editionName() string {
	return "standard"
}
