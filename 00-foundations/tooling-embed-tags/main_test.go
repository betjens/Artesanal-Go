// ES: Pruebas de recursos incrustados con embed.FS, fstest.MapFS y metadatos de build tags.
// EN: Tests for embedded assets with embed.FS, fstest.MapFS, and build tag metadata.
package main

import (
	"strings"
	"testing"
	"testing/fstest"
)

// ES: TestLoadBannerFromEmbeddedFS verifica que el activo real quedo compilado en el binario.
// EN: TestLoadBannerFromEmbeddedFS verifies that the real asset was compiled into the binary.
func TestLoadBannerFromEmbeddedFS(t *testing.T) {
	got, err := loadBanner(embeddedAssets)
	if err != nil {
		t.Fatalf("loadBanner(embeddedAssets) error: %v", err)
	}
	if !strings.Contains(got, "Artesanal Go") {
		t.Fatalf("banner = %q, want substring %q", got, "Artesanal Go")
	}
}

// ES: TestLoadBannerWithMapFS demuestra pruebas aisladas del sistema de archivos usando fstest.
// EN: TestLoadBannerWithMapFS demonstrates isolated filesystem testing using fstest.
func TestLoadBannerWithMapFS(t *testing.T) {
	// ES: Simulamos el archivo en memoria y verificamos que se recorten los espacios sobrantes.
	// EN: Simulate the file in memory and verify that surrounding whitespace is trimmed.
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

	// ES: Comprobamos que un sistema de archivos vacio produzca error al buscar el banner.
	// EN: Verify that an empty filesystem returns an error when looking up the banner.
	if _, err := loadBanner(fstest.MapFS{}); err == nil {
		t.Fatal("loadBanner on empty FS succeeded, want error")
	}
}

// ES: TestEditionAndBuildInfo comprueba el build tag activo y la lectura de metadatos del binario.
// EN: TestEditionAndBuildInfo verifies the active build tag and binary metadata reading.
func TestEditionAndBuildInfo(t *testing.T) {
	edition := editionName()
	if edition != "standard" && edition != "minimal" {
		t.Fatalf("unexpected edition %q", edition)
	}
	if version := goToolchainVersion(); version == "" {
		t.Fatal("goToolchainVersion returned empty string")
	}
}
