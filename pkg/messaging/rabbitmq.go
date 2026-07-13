package messaging

import (
	"context"

	"github.com/banggibima/gin-clean-boilerplate/config"
	"github.com/banggibima/gin-clean-boilerplate/pkg/errors"
	"github.com/banggibima/gin-clean-boilerplate/pkg/logger"
	"github.com/rabbitmq/amqp091-go"
	"go.uber.org/zap"
)

var connection *amqp091.Connection
var channel *amqp091.Channel

func NewRabbitMQ(ctx context.Context) error {
	conn, err := amqp091.Dial(config.Env.RabbitMQURL)
	if err != nil {
		logger.Log.Error(
			"failed connect rabbitmq",
			zap.Error(err),
		)

		return errors.NewInfrastructureError(
			"RabbitMQ connection failed",
		)
	}

	conn.NotifyClose(make(chan *amqp091.Error))

	ch, err := conn.Channel()
	if err != nil {
		conn.Close()

		logger.Log.Error(
			"failed create rabbitmq channel",
			zap.Error(err),
		)

		return errors.NewInfrastructureError(
			"RabbitMQ connection failed",
		)
	}

	_, err = ch.QueueDeclare(
		"default",
		true,
		false,
		false,
		false,
		nil,
	)

	if err != nil {
		ch.Close()
		conn.Close()

		logger.Log.Error(
			"failed declare rabbitmq queue",
			zap.Error(err),
		)

		return errors.NewInfrastructureError(
			"RabbitMQ connection failed",
		)
	}

	connection = conn
	channel = ch

	logger.Log.Info("RabbitMQ connected")

	return nil
}

func GetRabbitMQChannel() (*amqp091.Channel, error) {
	if channel == nil {
		return nil, errors.NewInfrastructureError(
			"RabbitMQ channel is not connected",
		)
	}

	return channel, nil
}

func DisconnectRabbitMQ() error {
	if channel != nil {
		if err := channel.Close(); err != nil {
			return err
		}
	}

	if connection != nil {
		if err := connection.Close(); err != nil {
			return err
		}
	}

	return nil
}
