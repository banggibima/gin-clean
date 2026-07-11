package main

import (
	"context"

	"github.com/banggibima/gin-clean/pkg/database"
	"github.com/banggibima/gin-clean/pkg/logger"
	"go.uber.org/zap"
	"golang.org/x/crypto/bcrypt"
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

	logger.Log.Info("Running seed...")

	password, err := bcrypt.GenerateFromPassword(
		[]byte("password"),
		bcrypt.DefaultCost,
	)

	if err != nil {
		logger.Log.Fatal(
			"failed hash password",
			zap.Error(err),
		)
	}

	_, err = database.Pool.Exec(
		ctx,
		`
		INSERT INTO users (
			id,
			name,
			email,
			password,
			created_at,
			updated_at
		)
		VALUES (
			gen_random_uuid(),
			$1,
			$2,
			$3,
			NOW(),
			NOW()
		)
		ON CONFLICT (email) DO NOTHING
		`,
		"Admin",
		"admin@example.com",
		string(password),
	)

	if err != nil {
		logger.Log.Fatal(
			"failed insert seed user",
			zap.Error(err),
		)
	}

	logger.Log.Info("Seed completed")
}
