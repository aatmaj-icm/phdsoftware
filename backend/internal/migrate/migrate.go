package migrate

import (
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"

	gomigrate "github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
)

func Up(databaseURL string) error {
	dir, err := Dir()
	if err != nil {
		return err
	}
	src := url.URL{Scheme: "file", Path: filepath.ToSlash(dir)}
	m, err := gomigrate.New(src.String(), databaseURL)
	if err != nil {
		return fmt.Errorf("migrate open: %w", err)
	}
	defer m.Close()
	if err := m.Up(); err != nil && !errors.Is(err, gomigrate.ErrNoChange) {
		return fmt.Errorf("migrate up: %w", err)
	}
	return nil
}

// Dir locates backend/migrations from the process working directory or the binary path.
func Dir() (string, error) {
	if d := os.Getenv("MIGRATIONS_DIR"); d != "" {
		if ok, _ := exists(d); ok {
			return d, nil
		}
		return "", fmt.Errorf("MIGRATIONS_DIR %s has no migrations", d)
	}
	var starts []string
	if cwd, err := os.Getwd(); err == nil {
		starts = append(starts, cwd)
	}
	if exe, err := os.Executable(); err == nil {
		starts = append(starts, filepath.Dir(exe))
	}
	for _, start := range starts {
		dir := start
		for i := 0; i < 8; i++ {
			for _, cand := range []string{
				filepath.Join(dir, "migrations"),
				filepath.Join(dir, "backend", "migrations"),
			} {
				if ok, _ := exists(cand); ok {
					return cand, nil
				}
			}
			parent := filepath.Dir(dir)
			if parent == dir {
				break
			}
			dir = parent
		}
	}
	return "", fmt.Errorf("migrations directory not found")
}

func exists(dir string) (bool, error) {
	st, err := os.Stat(filepath.Join(dir, "000001_init.up.sql"))
	if err != nil {
		return false, err
	}
	return !st.IsDir(), nil
}
