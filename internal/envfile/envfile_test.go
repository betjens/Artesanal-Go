package envfile

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

// TestLoadFileParsesEntriesAndPreservesExistingEnv verifica carga, comentarios y precedencia.
func TestLoadFileParsesEntriesAndPreservesExistingEnv(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, ".env")
	content := "# comentario\n\nAPP_PORT = 9090 \nEXISTING_KEY=from_file\nEMPTY_VAL=\n"
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}

	t.Setenv("EXISTING_KEY", "from_env")
	_ = os.Unsetenv("APP_PORT")
	_ = os.Unsetenv("EMPTY_VAL")
	t.Cleanup(func() {
		_ = os.Unsetenv("APP_PORT")
		_ = os.Unsetenv("EMPTY_VAL")
	})

	if err := LoadFile(path); err != nil {
		t.Fatalf("LoadFile returned error: %v", err)
	}
	if got := os.Getenv("APP_PORT"); got != "9090" {
		t.Fatalf("APP_PORT = %q, want %q", got, "9090")
	}
	if got := os.Getenv("EXISTING_KEY"); got != "from_env" {
		t.Fatalf("EXISTING_KEY = %q, want %q", got, "from_env")
	}
	if val, ok := os.LookupEnv("EMPTY_VAL"); !ok || val != "" {
		t.Fatalf("EMPTY_VAL = %q (ok=%t), want empty present var", val, ok)
	}
}

// TestLoadFileRejectsMalformedLine comprueba el rechazo de lineas sin clave o separador.
func TestLoadFileRejectsMalformedLine(t *testing.T) {
	for _, sample := range []string{"NO_EQUALS_SIGN\n", " =value\n"} {
		path := filepath.Join(t.TempDir(), ".env")
		if err := os.WriteFile(path, []byte(sample), 0o600); err != nil {
			t.Fatal(err)
		}
		if err := LoadFile(path); err == nil {
			t.Fatalf("LoadFile(%q) succeeded, want error", sample)
		}
	}
}

// TestLoadMissingDefaultFileReturnsNotExist comprueba el error estandar cuando no hay archivo.
func TestLoadMissingDefaultFileReturnsNotExist(t *testing.T) {
	err := LoadFile(filepath.Join(t.TempDir(), "missing.env"))
	if !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("LoadFile error = %v, want os.ErrNotExist", err)
	}
}
