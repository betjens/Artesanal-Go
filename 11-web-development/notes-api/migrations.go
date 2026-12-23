// ES: Gestiona migraciones SQL versionadas embebidas con aplicacion idempotente hacia adelante y rollback del ultimo paso.
// EN: Manages embedded versioned SQL migrations with idempotent forward application and single-step rollback.
package main

import (
	"context"
	"embed"
	"fmt"
	"io/fs"
	"sort"
	"strings"
)

// ES: embeddedMigrations contiene los archivos `.up.sql` y `.down.sql` compilados dentro del binario.
// EN: embeddedMigrations holds the `.up.sql` and `.down.sql` files compiled into the binary.
//
//go:embed migrations/*.sql
var embeddedMigrations embed.FS

// ES: sqlMigrationExecutor abstrae un motor SQL (database/sql o fake en memoria) para ejecutar migraciones versionadas.
// EN: sqlMigrationExecutor abstracts a SQL engine (database/sql or in-memory fake) to run versioned migrations.
type sqlMigrationExecutor interface {
	ExecSQL(ctx context.Context, version, statement string) error
	RollbackSQL(ctx context.Context, version, statement string) error
	AppliedVersions() []string
}

// ES: fakeSQLMigrationTarget verifica orden, idempotencia y rollback de migraciones SQL localmente sin PostgreSQL.
// EN: fakeSQLMigrationTarget verifies order, idempotency, and rollback of SQL migrations locally without PostgreSQL.
type fakeSQLMigrationTarget struct {
	applied    map[string]bool
	historyLog []string
}

// ES: newFakeSQLMigrationTarget inicializa el ejecutor fake de migraciones en memoria.
// EN: newFakeSQLMigrationTarget initializes the in-memory fake migration executor.
func newFakeSQLMigrationTarget() *fakeSQLMigrationTarget {
	return &fakeSQLMigrationTarget{applied: make(map[string]bool)}
}

// ES: ExecSQL valida que la sentencia `.up.sql` no este vacia y registra la version como aplicada.
// EN: ExecSQL validates that the `.up.sql` statement is non-empty and records the version as applied.
func (target *fakeSQLMigrationTarget) ExecSQL(ctx context.Context, version, statement string) error {
	// ES: Comprobar cancelacion del contexto y contenido SQL antes de registrar la migracion.
	// EN: Check context cancellation and SQL content before recording the migration.
	if err := ctx.Err(); err != nil {
		return err
	}
	if strings.TrimSpace(statement) == "" {
		return fmt.Errorf("empty up migration %s", version)
	}
	target.applied[version] = true
	target.historyLog = append(target.historyLog, "up:"+version)
	return nil
}

// ES: RollbackSQL valida la sentencia `.down.sql` y elimina la version del conjunto aplicado.
// EN: RollbackSQL validates the `.down.sql` statement and removes the version from the applied set.
func (target *fakeSQLMigrationTarget) RollbackSQL(ctx context.Context, version, statement string) error {
	// ES: Comprobar cancelacion del contexto y sentencia de reversion antes de desaplicar la version.
	// EN: Check context cancellation and rollback statement before unapplying the version.
	if err := ctx.Err(); err != nil {
		return err
	}
	if strings.TrimSpace(statement) == "" {
		return fmt.Errorf("empty down migration %s", version)
	}
	delete(target.applied, version)
	target.historyLog = append(target.historyLog, "down:"+version)
	return nil
}

// ES: AppliedVersions devuelve las versiones aplicadas ordenadas lexicograficamente.
// EN: AppliedVersions returns the applied migration versions sorted lexicographically.
func (target *fakeSQLMigrationTarget) AppliedVersions() []string {
	// ES: Recolectar las claves activas y ordenarlas para garantizar ejecucion determinista.
	// EN: Collect active version keys and sort them to guarantee deterministic execution.
	out := make([]string, 0, len(target.applied))
	for v := range target.applied {
		out = append(out, v)
	}
	sort.Strings(out)
	return out
}

// ES: MigrateUp aplica en orden lexicografico todas las migraciones `.up.sql` pendientes desde filesystem.
// EN: MigrateUp applies all pending `.up.sql` migrations from filesystem in lexicographical order.
func MigrateUp(ctx context.Context, filesystem fs.FS, target sqlMigrationExecutor) error {
	// ES: Leer el directorio de migraciones e indexar las versiones que ya fueron aplicadas.
	// EN: Read the migrations directory and index versions that have already been applied.
	entries, err := fs.ReadDir(filesystem, "migrations")
	if err != nil {
		return err
	}
	appliedSet := make(map[string]bool)
	for _, v := range target.AppliedVersions() {
		appliedSet[v] = true
	}

	// ES: Filtrar y ordenar todos los archivos `.up.sql` disponibles.
	// EN: Filter and sort all available `.up.sql` files.
	var upFiles []string
	for _, entry := range entries {
		if !entry.IsDir() && strings.HasSuffix(entry.Name(), ".up.sql") {
			upFiles = append(upFiles, entry.Name())
		}
	}
	sort.Strings(upFiles)

	// ES: Ejecutar secuencialmente solo las versiones pendientes.
	// EN: Sequentially execute only the pending migration versions.
	for _, fileName := range upFiles {
		version := strings.TrimSuffix(fileName, ".up.sql")
		if appliedSet[version] {
			continue
		}
		raw, err := fs.ReadFile(filesystem, "migrations/"+fileName)
		if err != nil {
			return err
		}
		if err := target.ExecSQL(ctx, version, string(raw)); err != nil {
			return err
		}
	}
	return nil
}

// ES: MigrateDownLast revierte la ultima migracion aplicada ejecutando su archivo `.down.sql` correspondiente.
// EN: MigrateDownLast reverts the most recently applied migration by running its matching `.down.sql` file.
func MigrateDownLast(ctx context.Context, filesystem fs.FS, target sqlMigrationExecutor) error {
	// ES: Identificar la ultima version aplicada y cargar su script `.down.sql` para revertirla.
	// EN: Identify the latest applied version and load its `.down.sql` script to roll it back.
	applied := target.AppliedVersions()
	if len(applied) == 0 {
		return nil
	}
	lastVersion := applied[len(applied)-1]
	raw, err := fs.ReadFile(filesystem, "migrations/"+lastVersion+".down.sql")
	if err != nil {
		return err
	}
	return target.RollbackSQL(ctx, lastVersion, string(raw))
}
