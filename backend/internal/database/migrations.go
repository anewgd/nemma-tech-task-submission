package database

import (
	"errors"
	"io/fs"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/pgx/v5"   // pgx5 driver
	_ "github.com/golang-migrate/migrate/v4/database/postgres" // postgres / postgresql driver
	"github.com/golang-migrate/migrate/v4/source/iofs"
)

// Migrate applies all pending up migrations using golang-migrate.
// It is safe to call on a database that is already up-to-date (ErrNoChange
// is treated as success).
//
// databaseURL must be a postgres:// or postgresql:// URL — the same value
// used to connect the pgxpool. migrationsFS must be the fs.FS rooted at the
// directory that contains *.up.sql / *.down.sql files.
func Migrate(databaseURL string, migrationsFS fs.FS) error {
	// Build the iofs source from our embedded filesystem.
	src, err := iofs.New(migrationsFS, ".")
	if err != nil {
		return errors.New("create migration source: " + err.Error())
	}

	m, err := migrate.NewWithSourceInstance("iofs", src, databaseURL)
	if err != nil {
		return errors.New("create migrator: " + err.Error())
	}
	defer m.Close()

	if err := m.Up(); err != nil && !errors.Is(err, migrate.ErrNoChange) {
		return errors.New("run migrations: " + err.Error())
	}

	return nil
}
