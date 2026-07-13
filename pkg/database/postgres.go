package database

import (
	"context"

	"github.com/banggibima/gin-clean-boilerplate/config"
	"github.com/banggibima/gin-clean-boilerplate/pkg/errors"
	"github.com/banggibima/gin-clean-boilerplate/pkg/logger"
	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/zap"
)

var Pool *pgxpool.Pool

func NewPostgres(ctx context.Context) error {
	pool, err := pgxpool.New(ctx, config.Env.DatabaseURL)
	if err != nil {
		logger.Log.Error(
			"failed create postgres connection",
			zap.Error(err),
		)

		return errors.NewInfrastructureError(
			"PostgreSQL connection failed",
		)
	}

	if err := pool.Ping(ctx); err != nil {
		pool.Close()

		logger.Log.Error(
			"failed ping postgres",
			zap.Error(err),
		)

		return errors.NewInfrastructureError(
			"PostgreSQL connection failed",
		)
	}

	Pool = pool

	logger.Log.Info("PostgreSQL connected")

	return nil
}

func ClosePostgres() {
	if Pool != nil {
		Pool.Close()
	}
}
