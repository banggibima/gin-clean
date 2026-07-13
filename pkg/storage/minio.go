package storage

import (
	"context"
	"fmt"

	"github.com/banggibima/gin-clean-boilerplate/config"
	"github.com/banggibima/gin-clean-boilerplate/pkg/errors"
	"github.com/banggibima/gin-clean-boilerplate/pkg/logger"
	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
	"go.uber.org/zap"
)

var MinIO *minio.Client

func NewMinIO(ctx context.Context) error {
	endpoint := fmt.Sprintf(
		"%s:%d",
		config.Env.MinIOEndpoint,
		config.Env.MinIOPort,
	)

	client, err := minio.New(endpoint, &minio.Options{
		Creds: credentials.NewStaticV4(
			config.Env.MinIOAccessKey,
			config.Env.MinIOSecretKey,
			"",
		),
		Secure: false,
	})

	if err != nil {
		logger.Log.Error(
			"failed create minio client",
			zap.Error(err),
		)

		return errors.NewInfrastructureError(
			"MinIO connection failed",
		)
	}

	exists, err := client.BucketExists(
		ctx,
		config.Env.MinIOBucket,
	)

	if err != nil {
		logger.Log.Error(
			"failed check minio bucket",
			zap.Error(err),
		)

		return errors.NewInfrastructureError(
			"MinIO connection failed",
		)
	}

	if !exists {
		err := client.MakeBucket(
			ctx,
			config.Env.MinIOBucket,
			minio.MakeBucketOptions{},
		)

		if err != nil {
			logger.Log.Error(
				"failed create minio bucket",
				zap.Error(err),
			)

			return errors.NewInfrastructureError(
				"MinIO connection failed",
			)
		}

		logger.Log.Info(
			"MinIO bucket created",
			zap.String("bucket", config.Env.MinIOBucket),
		)
	}

	MinIO = client

	logger.Log.Info("MinIO connected")

	return nil
}
