package logger

import (
	"go.uber.org/zap"
)

var Log *zap.Logger

func New() error {
	logger, err := zap.NewDevelopment()
	if err != nil {
		return err
	}

	Log = logger

	return nil
}

func Sync() {
	if Log != nil {
		_ = Log.Sync()
	}
}
