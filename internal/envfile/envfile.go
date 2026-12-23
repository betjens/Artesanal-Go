// ES: Paquete envfile carga variables de entorno desde archivos .env sin dependencias externas.
// EN: Package envfile loads environment variables from .env files without external dependencies.
package envfile

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

// ES: Load lee pares KEY=VALUE desde .env y conserva las variables ya definidas en el proceso.
// EN: Load reads KEY=VALUE pairs from .env while preserving variables already defined in the process.
func Load() error {
	return LoadFile(".env")
}

// ES: LoadFile lee pares KEY=VALUE desde path sin sobrescribir variables ya presentes en el entorno.
// EN: LoadFile reads KEY=VALUE pairs from path without overwriting variables already present in the environment.
func LoadFile(path string) error {
	// ES: Abrimos el archivo .env y aseguramos su cierre al salir de la funcion.
	// EN: Open the .env file and ensure it is closed when leaving the function.
	file, err := os.Open(path)
	if err != nil {
		return err
	}
	defer file.Close()

	// ES: Recorremos el archivo linea por linea ignorando comentarios y lineas vacias.
	// EN: Scan the file line by line, ignoring comments and blank lines.
	scanner := bufio.NewScanner(file)
	for line := 1; scanner.Scan(); line++ {
		value := strings.TrimSpace(scanner.Text())
		if value == "" || strings.HasPrefix(value, "#") {
			continue
		}
		// ES: Separamos clave y valor validando que exista el delimitador '=' y una clave no vacia.
		// EN: Split key and value, validating that the '=' delimiter and a non-empty key exist.
		key, setting, found := strings.Cut(value, "=")
		key = strings.TrimSpace(key)
		if !found || key == "" {
			return fmt.Errorf("invalid .env entry on line %d", line)
		}
		// ES: Solo definimos la variable si no existe previamente en el entorno del proceso.
		// EN: Only set the variable if it does not already exist in the process environment.
		if _, exists := os.LookupEnv(key); !exists {
			if err := os.Setenv(key, strings.TrimSpace(setting)); err != nil {
				return err
			}
		}
	}
	return scanner.Err()
}
