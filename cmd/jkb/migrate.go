package main

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/ReanSn0w/justkb/internal/config"
	"github.com/ReanSn0w/justkb/internal/database"
	"github.com/pressly/goose/v3"
)

func runMigrate(args []string) error {
	const usage = "Usage: jkb migrate <up|down|status>"
	if len(args) != 1 {
		return errors.New(usage)
	}
	migrate := goose.Up
	switch args[0] {
	case "up":
	case "down":
		migrate = goose.Down
	case "status":
		migrate = goose.Status
	case "help", "-h", "--help":
		fmt.Println(usage)
		return nil
	default:
		return fmt.Errorf("unknown migration command %q; %s", args[0], usage)
	}
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	db, err := database.Open(ctx, cfg.DatabasePath)
	if err != nil {
		return err
	}
	defer db.Close()
	if err := goose.SetDialect("sqlite3"); err != nil {
		return err
	}
	return migrate(db, "migrations")
}
