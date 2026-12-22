package main

import (
	"embed"
	"fmt"
	"io/fs"
	"runtime/debug"
	"strings"
)

//go:embed assets/banner.txt
var embeddedAssets embed.FS

// loadBanner lee el mensaje desde cualquier fs.FS para desacoplar pruebas con fstest.MapFS.
func loadBanner(filesystem fs.FS) (string, error) {
	raw, err := fs.ReadFile(filesystem, "assets/banner.txt")
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(raw)), nil
}

// goToolchainVersion extrae la version del compilador registrada en el binario.
func goToolchainVersion() string {
	info, ok := debug.ReadBuildInfo()
	if !ok || info.GoVersion == "" {
		return "unknown"
	}
	return info.GoVersion
}

func main() {
	banner, err := loadBanner(embeddedAssets)
	if err != nil {
		fmt.Println("banner error:", err)
		return
	}
	fmt.Printf("banner: %s | edition: %s | toolchain: %s\n", banner, editionName(), goToolchainVersion())
}
