package kafka

import (
	"context"

	"github.com/segmentio/kafka-go"
)

var writer *kafka.Writer

func InitProducer() {
	writer = &kafka.Writer{
		Addr:  kafka.TCP("kafka:9092"),
		Topic: "shipment.created",
	}
}

func PublishShipmentCreated(key, value []byte) error {
	return writer.WriteMessages(context.Background(), kafka.Message{
		Key:   key,
		Value: value,
	})
}
