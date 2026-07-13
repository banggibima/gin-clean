package main

import (
	"context"
	"os"
	"path/filepath"
	"sort"

	"github.com/banggibima/gin-clean-boilerplate/pkg/database"
	"github.com/banggibima/gin-clean-boilerplate/pkg/logger"
	"go.uber.org/zap"
)

func main() {
	if err := logger.New(); err != nil {
		panic(err)
	}

	defer logger.Sync()

	ctx := context.Background()

	if err := database.NewPostgres(ctx); err != nil {
		logger.Log.Fatal(
			"failed connect database",
			zap.Error(err),
		)
	}

	defer database.ClosePostgres()

	db := database.Pool

	_, err := db.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS schema_migrations (
			version VARCHAR(255) PRIMARY KEY,
			applied_at TIMESTAMP NOT NULL DEFAULT NOW()
		)
	`)
	if err != nil {
		logger.Log.Fatal(
			"failed create schema migrations table",
			zap.Error(err),
		)
	}

	logger.Log.Info("Running migrations...")

	files, err := os.ReadDir("migrations")
	if err != nil {
		logger.Log.Fatal(
			"failed read migrations directory",
			zap.Error(err),
		)
	}

	var migrations []string

	for _, file := range files {
		if filepath.Ext(file.Name()) == ".sql" {
			migrations = append(migrations, file.Name())
		}
	}

	sort.Strings(migrations)

	for _, file := range migrations {
		var exists bool

		err := db.QueryRow(
			ctx,
			`
			SELECT EXISTS (
				SELECT 1
				FROM schema_migrations
				WHERE version = $1
			)
			`,
			file,
		).Scan(&exists)

		if err != nil {
			logger.Log.Fatal(
				"failed check migration",
				zap.Error(err),
			)
		}

		if exists {
			logger.Log.Info(
				"Skipped migration",
				zap.String("file", file),
			)

			continue
		}

		sql, err := os.ReadFile(
			filepath.Join("migrations", file),
		)

		if err != nil {
			logger.Log.Fatal(
				"failed read migration file",
				zap.Error(err),
			)
		}

		tx, err := db.Begin(ctx)
		if err != nil {
			logger.Log.Fatal(
				"failed begin transaction",
				zap.Error(err),
			)
		}

		_, err = tx.Exec(ctx, string(sql))
		if err != nil {
			tx.Rollback(ctx)

			logger.Log.Fatal(
				"failed execute migration",
				zap.Error(err),
			)
		}

		_, err = tx.Exec(
			ctx,
			`
			INSERT INTO schema_migrations (version)
			VALUES ($1)
			`,
			file,
		)

		if err != nil {
			tx.Rollback(ctx)

			logger.Log.Fatal(
				"failed save migration history",
				zap.Error(err),
			)
		}

		if err := tx.Commit(ctx); err != nil {
			logger.Log.Fatal(
				"failed commit migration",
				zap.Error(err),
			)
		}

		logger.Log.Info(
			"Applied migration",
			zap.String("file", file),
		)
	}

	logger.Log.Info("Migrations completed")
}
