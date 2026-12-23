// ES: Ejemplo de uso de go:embed, build tags e inspeccion de metadatos de compilacion.
// EN: Example demonstrating go:embed, build tags, and build metadata inspection.
package main

import (
	"embed"
	"fmt"
	"io/fs"
	"runtime/debug"
	"strings"
)

// ES: embeddedAssets incrusta el archivo banner.txt dentro del binario en tiempo de compilacion.
// EN: embeddedAssets embeds the banner.txt file into the binary at compile time.
//
//go:embed assets/banner.txt
var embeddedAssets embed.FS

// ES: loadBanner lee el mensaje desde cualquier fs.FS para desacoplar pruebas con fstest.MapFS.
// EN: loadBanner reads the banner message from any fs.FS to decouple tests using fstest.MapFS.
func loadBanner(filesystem fs.FS) (string, error) {
	raw, err := fs.ReadFile(filesystem, "assets/banner.txt")
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(raw)), nil
}

// ES: goToolchainVersion extrae la version del compilador registrada en el binario.
// EN: goToolchainVersion extracts the compiler toolchain version recorded in the binary.
func goToolchainVersion() string {
	info, ok := debug.ReadBuildInfo()
	if !ok || info.GoVersion == "" {
		return "unknown"
	}
	return info.GoVersion
}

// ES: main carga el banner incrustado e imprime la edicion activa junto con la version de Go.
// EN: main loads the embedded banner and prints the active edition along with the Go version.
func main() {
	banner, err := loadBanner(embeddedAssets)
	if err != nil {
		fmt.Println("banner error:", err)
		return
	}
	fmt.Printf("banner: %s | edition: %s | toolchain: %s\n", banner, editionName(), goToolchainVersion())
}
