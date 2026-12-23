//go:build minimal

// ES: Variante minimal del ejecutable seleccionada mediante el build tag minimal.
// EN: Minimal variant of the executable selected via the minimal build tag.
package main

// ES: editionName identifica la variante compilada con -tags=minimal.
// EN: editionName identifies the variant compiled with -tags=minimal.
func editionName() string {
	return "minimal"
}
