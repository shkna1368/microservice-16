package kafka

import (
	"context"

	"report-service/logger"

	"github.com/segmentio/kafka-go"
)

func StartConsumer(l *logger.Logger) {
	readers := []*kafka.Reader{
		kafka.NewReader(kafka.ReaderConfig{
			Brokers: []string{"kafka:9092"},
			Topic:   "order.placed",
			GroupID: "report-service",
		}),
		kafka.NewReader(kafka.ReaderConfig{
			Brokers: []string{"kafka:9092"},
			Topic:   "payment.completed",
			GroupID: "report-service",
		}),
	}

	for _, r := range readers {
		go func(reader *kafka.Reader) {
			for {
				msg, err := reader.ReadMessage(context.Background())
				if err != nil {
					l.Log("kafka read error: " + err.Error())
					return
				}
				l.Log("consumed: " + string(msg.Topic) + " " + string(msg.Value))
			}
		}(r)
	}
}
