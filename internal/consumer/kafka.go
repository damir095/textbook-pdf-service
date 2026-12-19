package consumer

import (
	"context"
	"github.com/segmentio/kafka-go"
	"log"
	"textbook/internal/messaging"
	"textbook/internal/models"
	"time"
)

type Handler func(context.Context, models.Event) error

func Run(ctx context.Context, address, topic, group string, handle Handler) error {
	r := kafka.NewReader(kafka.ReaderConfig{Brokers: []string{address}, Topic: topic, GroupID: group, MaxBytes: 16 << 20, StartOffset: kafka.FirstOffset})
	defer r.Close()
	for ctx.Err() == nil {
		msg, err := r.FetchMessage(ctx)
		if err != nil {
			return err
		}
		ev, err := messaging.Decode(msg.Value)
		if err != nil {
			return err
		}
		for {
			if err = handle(ctx, ev); err == nil {
				break
			}
			log.Printf("%s %s: %v", topic, ev.ID, err)
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(time.Second):
			}
		}
		if err = r.CommitMessages(ctx, msg); err != nil {
			return err
		}
	}
	return ctx.Err()
}
