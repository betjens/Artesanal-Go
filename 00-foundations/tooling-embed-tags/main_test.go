package main

import (
	"strings"
	"testing"
	"testing/fstest"
)

// TestLoadBannerFromEmbeddedFS verifica que el activo real quedo compilado en el binario.
func TestLoadBannerFromEmbeddedFS(t *testing.T) {
	got, err := loadBanner(embeddedAssets)
	if err != nil {
		t.Fatalf("loadBanner(embeddedAssets) error: %v", err)
	}
	if !strings.Contains(got, "Artesanal Go") {
		t.Fatalf("banner = %q, want substring %q", got, "Artesanal Go")
	}
}

// TestLoadBannerWithMapFS demuestra pruebas aisladas del sistema de archivos usando fstest.
func TestLoadBannerWithMapFS(t *testing.T) {
	fakeFS := fstest.MapFS{
		"assets/banner.txt": &fstest.MapFile{Data: []byte("  Banner de prueba \n")},
	}
	got, err := loadBanner(fakeFS)
	if err != nil {
		t.Fatalf("loadBanner(fakeFS) error: %v", err)
	}
	if got != "Banner de prueba" {
		t.Fatalf("loadBanner(fakeFS) = %q, want %q", got, "Banner de prueba")
	}

	if _, err := loadBanner(fstest.MapFS{}); err == nil {
		t.Fatal("loadBanner on empty FS succeeded, want error")
	}
}

// TestEditionAndBuildInfo comprueba el build tag activo y la lectura de metadatos del binario.
func TestEditionAndBuildInfo(t *testing.T) {
	edition := editionName()
	if edition != "standard" && edition != "minimal" {
		t.Fatalf("unexpected edition %q", edition)
	}
	if version := goToolchainVersion(); version == "" {
		t.Fatal("goToolchainVersion returned empty string")
	}
}
