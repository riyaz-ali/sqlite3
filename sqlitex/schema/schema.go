// Package schema provides utility functions to apply sqlite migrations.
package schema

import (
	"fmt"
	"sort"

	"crawshaw.io/sqlite"
	"crawshaw.io/sqlite/sqlitex"
)

// Apply applies all pending schema migrations to the database.
func Apply(c *sqlite.Conn, migrations []Migration) (err error) {
	defer sqlitex.Save(c)(&err)

	getVersion := func() int {
		var v int
		_ = sqlitex.Exec(c, "PRAGMA user_version",
			func(stmt *sqlite.Stmt) error { v = int(stmt.GetInt64("user_version")); return nil })
		return v
	}

	setVersion := func(v int64) error {
		return sqlitex.Exec(c, fmt.Sprintf("PRAGMA user_version = %d", v), nil)
	}

	// sort in ascending order of version
	sort.SliceStable(migrations, func(i, j int) bool {
		return migrations[i].Version() < migrations[j].Version()
	})

	for _, mg := range migrations {
		if mg.Version() <= getVersion() {
			continue
		}

		if err = mg.Apply(c); err != nil {
			return fmt.Errorf("failed to apply migration: name=%s\tversion=%d; %v", mg.Name(), mg.Version(), err)
		}

		if err = setVersion(int64(mg.Version())); err != nil {
			return fmt.Errorf("failed to update version to v%d; %v", mg.Version(), err)
		}
	}

	return nil
}
