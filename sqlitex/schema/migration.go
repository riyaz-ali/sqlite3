package schema

import (
	"bytes"
	"fmt"
	"io/fs"
	"path"

	"crawshaw.io/sqlite"
	"crawshaw.io/sqlite/sqlitex"
)

// Migration represents a single sql migration that can apply any combination of DDL + DML to alter the database.
type Migration interface {
	// Name returns the user-friendly name of the migration.
	Name() string

	// Version returns an incremental version number for this migration
	Version() int

	// Apply applies the given migration to the provided connection
	Apply(*sqlite.Conn) error
}

type embeddedMigration struct {
	name string
	buf  bytes.Buffer
}

func (e *embeddedMigration) Name() string               { return e.name }
func (e *embeddedMigration) Version() (v int)           { _, _ = fmt.Sscanf(e.Name(), "v%d.sql", &v); return v }
func (e *embeddedMigration) Apply(c *sqlite.Conn) error { return sqlitex.ExecScript(c, e.buf.String()) }

// ReadFrom reads sql migration files from the given database and returns a slice of Migration.
func ReadFrom(root fs.FS) []Migration {
	var all []Migration
	_ = fs.WalkDir(root, ".", func(name string, d fs.DirEntry, _ error) error {
		if d.IsDir() {
			return nil
		}

		var file, _ = root.Open(name) // no need to close on embedded file
		var buf bytes.Buffer
		_, _ = buf.ReadFrom(file)

		all = append(all, &embeddedMigration{name: path.Base(name), buf: buf})

		return nil
	})
	return all
}
