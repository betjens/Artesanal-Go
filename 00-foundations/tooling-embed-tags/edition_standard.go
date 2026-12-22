//go:build !minimal

package main

// editionName identifica la compilacion predeterminada cuando no se activa el build tag minimal.
func editionName() string {
	return "standard"
}
