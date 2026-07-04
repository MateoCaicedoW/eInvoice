package main

import (
	"log/slog"

	"factura-electronica/internal"
	"factura-electronica/internal/migrations"

	_ "modernc.org/sqlite"
	"go.leapkit.dev/core/db"
)

// The migrate command is used to ship our application
// with the latest database schema migrator. which can be invoked
// by running `migrate`.
func main() {
	conn, err := internal.DBFn()
	if err != nil {
		slog.Error("connecting to the database", "error", err)
	}

	err = db.RunMigrations(migrations.All, conn)
	if err != nil {
		slog.Error("running migrations", "error", err)
	}
}
