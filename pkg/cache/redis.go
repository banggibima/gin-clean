package cache

import (
	"context"

	"github.com/banggibima/gin-clean-boilerplate/config"
	"github.com/banggibima/gin-clean-boilerplate/pkg/errors"
	"github.com/banggibima/gin-clean-boilerplate/pkg/logger"
	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
)

var Redis *redis.Client

func NewRedis(ctx context.Context) error {
	opts, err := redis.ParseURL(config.Env.RedisURL)
	if err != nil {
		logger.Log.Error(
			"failed parse redis url",
			zap.Error(err),
		)

		return errors.NewInfrastructureError(
			"Redis connection failed",
		)
	}

	client := redis.NewClient(opts)

	if err := client.Set(ctx, "healthcheck", "ok", 0).Err(); err != nil {
		logger.Log.Error(
			"failed connect redis",
			zap.Error(err),
		)

		client.Close()

		return errors.NewInfrastructureError(
			"Redis connection failed",
		)
	}

	Redis = client

	logger.Log.Info("Redis connected")

	return nil
}

func CloseRedis() {
	if Redis != nil {
		Redis.Close()
	}
}
