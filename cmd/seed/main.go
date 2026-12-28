// Command seed loads the sample data in dev/seed. It is safe to run again.
package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"path/filepath"

	"github.com/firmannf/mini-url-shortener/internal/config"
	"github.com/firmannf/mini-url-shortener/internal/database"
)

func main() {
	log.SetFlags(0)
	if err := run(context.Background(), "dev/seed"); err != nil {
		log.Fatal(err)
	}
}

func run(ctx context.Context, dir string) error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	db, err := database.Open(ctx, cfg.DatabasePath)
	if err != nil {
		return err
	}
	defer db.Close()

	files, err := filepath.Glob(filepath.Join(dir, "*.sql"))
	if err != nil {
		return err
	}
	for _, file := range files {
		script, err := os.ReadFile(file)
		if err != nil {
			return err
		}
		if _, err := db.ExecContext(ctx, string(script)); err != nil {
			return fmt.Errorf("seed %s: %w", file, err)
		}
	}
	log.Printf("loaded %d seed file(s)", len(files))
	return nil
}
