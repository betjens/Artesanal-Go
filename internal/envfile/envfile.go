package envfile

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

// Load lee pares KEY=VALUE y conserva las variables ya definidas en el proceso.
func Load() error {
	file, err := os.Open(".env")
	if err != nil {
		return err
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for line := 1; scanner.Scan(); line++ {
		value := strings.TrimSpace(scanner.Text())
		if value == "" || strings.HasPrefix(value, "#") {
			continue
		}
		key, setting, found := strings.Cut(value, "=")
		key = strings.TrimSpace(key)
		if !found || key == "" {
			return fmt.Errorf("invalid .env entry on line %d", line)
		}
		if _, exists := os.LookupEnv(key); !exists {
			if err := os.Setenv(key, strings.TrimSpace(setting)); err != nil {
				return err
			}
		}
	}
	return scanner.Err()
}
