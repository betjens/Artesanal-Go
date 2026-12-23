// ES: Pruebas unitarias para verificar el parseo y precedencia del cargador .env.
// EN: Unit tests verifying parsing and precedence rules of the .env loader.
package envfile

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

// ES: TestLoadFileParsesEntriesAndPreservesExistingEnv verifica carga, comentarios y precedencia.
// EN: TestLoadFileParsesEntriesAndPreservesExistingEnv verifies loading, comments, and environment precedence.
func TestLoadFileParsesEntriesAndPreservesExistingEnv(t *testing.T) {
	// ES: Creamos un archivo .env temporal con comentarios, espacios y valores vacios.
	// EN: Create a temporary .env file containing comments, whitespace, and empty values.
	dir := t.TempDir()
	path := filepath.Join(dir, ".env")
	content := "# comentario\n\nAPP_PORT = 9090 \nEXISTING_KEY=from_file\nEMPTY_VAL=\n"
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}

	// ES: Preparamos el estado del entorno para comprobar que las claves existentes no se sobrescriben.
	// EN: Prepare environment state to verify that existing keys are not overwritten.
	t.Setenv("EXISTING_KEY", "from_env")
	_ = os.Unsetenv("APP_PORT")
	_ = os.Unsetenv("EMPTY_VAL")
	t.Cleanup(func() {
		_ = os.Unsetenv("APP_PORT")
		_ = os.Unsetenv("EMPTY_VAL")
	})

	// ES: Ejecutamos LoadFile y validamos cada variable resultante en el entorno.
	// EN: Execute LoadFile and validate each resulting variable in the environment.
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

// ES: TestLoadFileRejectsMalformedLine comprueba el rechazo de lineas sin clave o separador.
// EN: TestLoadFileRejectsMalformedLine verifies rejection of lines missing a key or separator.
func TestLoadFileRejectsMalformedLine(t *testing.T) {
	for _, sample := range []string{"NO_EQUALS_SIGN\n", " =value\n"} {
		// ES: Escribimos la entrada invalida y confirmamos que LoadFile devuelva error.
		// EN: Write the invalid entry and confirm that LoadFile returns an error.
		path := filepath.Join(t.TempDir(), ".env")
		if err := os.WriteFile(path, []byte(sample), 0o600); err != nil {
			t.Fatal(err)
		}
		if err := LoadFile(path); err == nil {
			t.Fatalf("LoadFile(%q) succeeded, want error", sample)
		}
	}
}

// ES: TestLoadMissingDefaultFileReturnsNotExist comprueba el error estandar cuando no hay archivo.
// EN: TestLoadMissingDefaultFileReturnsNotExist verifies the standard error when the file is missing.
func TestLoadMissingDefaultFileReturnsNotExist(t *testing.T) {
	err := LoadFile(filepath.Join(t.TempDir(), "missing.env"))
	if !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("LoadFile error = %v, want os.ErrNotExist", err)
	}
}
