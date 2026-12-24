package main

import (
	"context"
	"database/sql"
	"time"

	"github.com/ReanSn0w/justkb/internal/config"
	"github.com/ReanSn0w/justkb/internal/database"
	"github.com/pressly/goose/v3"
)

type migrateCommands struct {
	Up     migrateUp     `command:"up" description:"Apply pending migrations"`
	Down   migrateDown   `command:"down" description:"Roll back the last migration"`
	Status migrateStatus `command:"status" description:"Show migration status"`
}

type migrateUp struct{}
type migrateDown struct{}
type migrateStatus struct{}

func (migrateUp) Execute([]string) error     { return runMigrate(goose.Up) }
func (migrateDown) Execute([]string) error   { return runMigrate(goose.Down) }
func (migrateStatus) Execute([]string) error { return runMigrate(goose.Status) }

func runMigrate(migrate func(*sql.DB, string, ...goose.OptionsFunc) error) error {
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
