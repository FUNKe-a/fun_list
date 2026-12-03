package db

import (
	"database/sql"
	migrate "github.com/rubenv/sql-migrate"
	"golang.org/x/crypto/bcrypt"
	"log/slog"
	_ "modernc.org/sqlite"
	"os"
	"path/filepath"
)

func Init(dbPath string) *sql.DB {
	if err := os.MkdirAll(filepath.Dir(dbPath), 0755); err != nil {
		slog.Error("Failed to create directory for database.", "err", err)
	}

	// SQLite ignores FOREIGN KEY constraints unless this is set on every
	// connection; the _pragma in the DSN does that for the whole pool.
	db, err := sql.Open("sqlite", dbPath+"?_pragma=foreign_keys(1)")
	if err != nil {
		slog.Error("Failed to open database.", "err", err)
	}

	migrations := &migrate.FileMigrationSource{
		Dir: "sqlc/migrations",
	}

	n, err := migrate.Exec(db, "sqlite3", migrations, migrate.Up)
	if err != nil {
		slog.Error("Failed to apply migration.", "err", err)
	}
	slog.Info("Applied migrations.", "amount", n)

	seedAdmin(db)

	// content_u, _ := os.ReadFile("db/test_data/app_users.sql")
	// content_d, _ := os.ReadFile("db/test_data/directors.sql")
	// content_m, _ := os.ReadFile("db/test_data/media.sql")
	// content_c, _ := os.ReadFile("db/test_data/comments.sql")
	//
	// db.Exec(string(content_u))
	// db.Exec(string(content_d))
	// db.Exec(string(content_m))
	// db.Exec(string(content_c))

	return db
}

// seedAdmin creates the user "admin" with password "admin" and the admin
// role, but only when there are no users at all (a brand-new database).
// Once anyone exists, it does nothing, so deleting or renaming it later
// sticks. Change the password from the profile page after the first login.
func seedAdmin(db *sql.DB) {
	hash, err := bcrypt.GenerateFromPassword([]byte("admin"), bcrypt.DefaultCost)
	if err != nil {
		slog.Error("Failed to hash the default admin password.", "err", err)
		return
	}

	// One statement, so the "no users yet?" check and the insert can't race
	res, err := db.Exec(`
		INSERT INTO app_users (username, password_hash, role)
		SELECT 'admin', ?, 'admin'
		WHERE NOT EXISTS (SELECT 1 FROM app_users)`, string(hash))
	if err != nil {
		slog.Error("Failed to create the default admin user.", "err", err)
		return
	}
	if n, _ := res.RowsAffected(); n > 0 {
		slog.Warn("No users found, created user \"admin\" with password \"admin\". Change the password after logging in.")
	}
}
