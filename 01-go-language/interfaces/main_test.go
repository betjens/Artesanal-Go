package main

import "testing"

// TestAreaOf comprueba el despacho de la interfaz hacia Rectangle.Area.
func TestAreaOf(t *testing.T) {
	got := areaOf(Rectangle{Width: 3, Height: 4})
	if got != 12 {
		t.Fatalf("areaOf(rectangle) = %d, want 12", got)
	}
}
