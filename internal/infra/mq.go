package infra

import (
	"context"
	"errors"
)

type Publisher interface {
	Publish(ctx context.Context, topic string, payload []byte) error
}

type NoopPublisher struct{}

func (n *NoopPublisher) Publish(_ context.Context, _ string, _ []byte) error {
	return nil
}

func NewPublisher(url string) (Publisher, error) {
	if url == "" {
		return &NoopPublisher{}, nil
	}
	return nil, errors.New("rabbitmq publisher is not implemented, keep RABBITMQ_URL empty for noop mode")
}
