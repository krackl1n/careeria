package repository_test

import (
	"database/sql"
	"io/fs"
	"testing"

	goose "github.com/pressly/goose/v3"

	"github.com/krackl1n/careeria/services/file/db"
)

func TestMigrations(t *testing.T) {
	for _, name := range []string{"down and up"} {
		t.Run(name, func(t *testing.T) {
			d := newDatabase(t)
			conn, err := sql.Open("pgx", d.dsn)
			requireError(t, err, nil)
			defer conn.Close()
			files, err := fs.Sub(db.Migrations(), "migrations")
			requireError(t, err, nil)
			provider, err := goose.NewProvider(goose.DialectPostgres, conn, files)
			requireError(t, err, nil)
			_, err = provider.Down(t.Context())
			requireError(t, err, nil)
			var count int
			err = conn.QueryRowContext(
				t.Context(),
				`SELECT count(*) FROM information_schema.tables WHERE table_schema='public' AND table_name IN ('files','upload_sessions','file_bindings','file_checks','file_cleanup_jobs')`,
			).Scan(&count)
			requireError(t, err, nil)
			if count != 0 {
				t.Fatalf("tables after down = %d", count)
			}
			_, err = provider.Up(t.Context())
			requireError(t, err, nil)
			d.storedJob(t)
		})
	}
}
