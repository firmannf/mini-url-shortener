// Command migrate applies every module's pending migrations.
package main

import (
	"context"
	"log"

	"github.com/firmannf/mini-url-shortener/internal/config"
	"github.com/firmannf/mini-url-shortener/internal/database"
	"github.com/firmannf/mini-url-shortener/modules/shortener"
)

func main() {
	log.SetFlags(0)
	if err := run(context.Background()); err != nil {
		log.Fatal(err)
	}
}

func run(ctx context.Context) error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	db, err := database.Open(ctx, cfg.DatabasePath)
	if err != nil {
		return err
	}
	defer db.Close()

	applied, err := database.Migrate(ctx, db, "shortener", shortener.Migrations)
	if err != nil {
		return err
	}
	log.Printf("migrations up to date (%d applied) in %s", len(applied), cfg.DatabasePath)
	return nil
}
