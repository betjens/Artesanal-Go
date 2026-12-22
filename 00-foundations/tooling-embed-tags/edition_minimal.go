//go:build minimal

package main

// editionName identifica la variante compilada con -tags=minimal.
func editionName() string {
	return "minimal"
}
