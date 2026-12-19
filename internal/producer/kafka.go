package producer

import (
	"context"
	"github.com/segmentio/kafka-go"
	"textbook/internal/messaging"
	"textbook/internal/models"
)

type Producer struct{ Writer *kafka.Writer }

func New(address string) *Producer {
	return &Producer{&kafka.Writer{Addr: kafka.TCP(address), Balancer: &kafka.Hash{}, RequiredAcks: kafka.RequireAll}}
}
func (p *Producer) Send(ctx context.Context, e models.Event) error {
	topic, data, err := messaging.Encode(e)
	if err != nil {
		return err
	}
	return p.Writer.WriteMessages(ctx, kafka.Message{Topic: topic, Key: []byte(e.ID), Value: data})
}
