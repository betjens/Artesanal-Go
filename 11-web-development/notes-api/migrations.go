package main

import (
	"context"
	"embed"
	"fmt"
	"io/fs"
	"sort"
	"strings"
)

//go:embed migrations/*.sql
var embeddedMigrations embed.FS

// sqlMigrationExecutor abstrae un motor SQL (database/sql o fake en memoria) para ejecutar migraciones versionadas.
type sqlMigrationExecutor interface {
	ExecSQL(ctx context.Context, version, statement string) error
	RollbackSQL(ctx context.Context, version, statement string) error
	AppliedVersions() []string
}

// fakeSQLMigrationTarget verifica orden, idempotencia y rollback de migraciones SQL localmente sin PostgreSQL.
type fakeSQLMigrationTarget struct {
	applied    map[string]bool
	historyLog []string
}

func newFakeSQLMigrationTarget() *fakeSQLMigrationTarget {
	return &fakeSQLMigrationTarget{applied: make(map[string]bool)}
}

func (target *fakeSQLMigrationTarget) ExecSQL(ctx context.Context, version, statement string) error {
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

func (target *fakeSQLMigrationTarget) RollbackSQL(ctx context.Context, version, statement string) error {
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

func (target *fakeSQLMigrationTarget) AppliedVersions() []string {
	out := make([]string, 0, len(target.applied))
	for v := range target.applied {
		out = append(out, v)
	}
	sort.Strings(out)
	return out
}

// MigrateUp aplica en orden lexicografico todas las migraciones `.up.sql` pendientes desde filesystem.
func MigrateUp(ctx context.Context, filesystem fs.FS, target sqlMigrationExecutor) error {
	entries, err := fs.ReadDir(filesystem, "migrations")
	if err != nil {
		return err
	}
	appliedSet := make(map[string]bool)
	for _, v := range target.AppliedVersions() {
		appliedSet[v] = true
	}

	var upFiles []string
	for _, entry := range entries {
		if !entry.IsDir() && strings.HasSuffix(entry.Name(), ".up.sql") {
			upFiles = append(upFiles, entry.Name())
		}
	}
	sort.Strings(upFiles)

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

// MigrateDownLast revierte la ultima migracion aplicada ejecutando su archivo `.down.sql` correspondiente.
func MigrateDownLast(ctx context.Context, filesystem fs.FS, target sqlMigrationExecutor) error {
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
