package repository_test

import (
	"database/sql"
	"io/fs"
	"testing"

	goose "github.com/pressly/goose/v3"

	"github.com/krackl1n/careeria/services/assessment/db"
)

func TestMigrations(t *testing.T) {
	for _, name := range []string{"up twice down all up again"} {
		t.Run(name, func(t *testing.T) {
			d := newDatabase(t)
			conn, err := sql.Open("pgx", d.migrationConfig.DSN)
			requireError(t, err, nil)
			defer conn.Close()
			files, err := fs.Sub(db.Migrations(), "migrations")
			requireError(t, err, nil)
			provider, err := goose.NewProvider(goose.DialectPostgres, conn, files)
			requireError(t, err, nil)
			paths, err := fs.Glob(files, "*.sql")
			requireError(t, err, nil)
			for range len(paths) {
				_, err = provider.Down(t.Context())
				requireError(t, err, nil)
			}
			var count int
			err = conn.QueryRowContext(t.Context(), "SELECT count(*) FROM information_schema.tables WHERE table_schema='public' AND table_name<>'goose_db_version'").Scan(&count)
			requireError(t, err, nil)
			if count != 0 {
				t.Fatalf("tables after rollback=%d", count)
			}
			_, err = provider.Up(t.Context())
			requireError(t, err, nil)
			d.published(t, true)
		})
	}
}
