package kafka

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/polaris/decision-engine/internal/domain"
	"github.com/segmentio/kafka-go"
)

// KafkaSignalIngester implements signal ingestion from Kafka
type KafkaSignalIngester struct {
	reader *kafka.Reader
	topic  string
	ch     chan *domain.Signal
}

// NewKafkaSignalIngester creates a new Kafka signal ingester
func NewKafkaSignalIngester(brokers []string, topic string) *KafkaSignalIngester {
	if len(brokers) == 0 {
		brokers = []string{"localhost:9092"}
	}
	if topic == "" {
		topic = "signals"
	}

	reader := kafka.NewReader(kafka.ReaderConfig{
		Brokers:     brokers,
		Topic:       topic,
		GroupID:     "polaris-decision-engine",
		MinBytes:    10e3, // 10KB
		MaxBytes:    10e6, // 10MB
		StartOffset: kafka.LastOffset,
		MaxWait:     10 * time.Second,
	})

	return &KafkaSignalIngester{
		reader: reader,
		topic:  topic,
		ch:     make(chan *domain.Signal, 100),
	}
}

// Close closes the Kafka reader
func (k *KafkaSignalIngester) Close() error {
	return k.reader.Close()
}

// IngestSignal publishes a signal to Kafka
func (k *KafkaSignalIngester) IngestSignal(ctx context.Context, signal *domain.Signal) error {
	data, err := json.Marshal(signal)
	if err != nil {
		return fmt.Errorf("failed to marshal signal: %w", err)
	}

	msg := kafka.Message{
		Key:   []byte(signal.ID),
		Value: data,
		Time:  time.Now(),
	}

	writer := &kafka.Writer{
		Addr:     kafka.TCP(k.reader.Config().Brokers...),
		Topic:    k.topic,
		Balancer: &kafka.LeastBytes{},
	}
	defer writer.Close()

	return writer.WriteMessages(ctx, msg)
}

// Stream returns a channel that yields signals from Kafka
func (k *KafkaSignalIngester) Stream(ctx context.Context) (<-chan *domain.Signal, error) {
	go func() {
		defer close(k.ch)

		for {
			select {
			case <-ctx.Done():
				return
			default:
				msg, err := k.reader.ReadMessage(ctx)
				if err != nil {
					if ctx.Err() != nil {
						return
					}
					continue
				}

				var signal domain.Signal
				if err := json.Unmarshal(msg.Value, &signal); err != nil {
					continue
				}

				// Set metadata from Kafka message if not present
				if signal.Metadata == nil {
					signal.Metadata = make(map[string]string)
				}
				signal.Metadata["kafka_offset"] = fmt.Sprintf("%d", msg.Offset)
				signal.Metadata["kafka_partition"] = fmt.Sprintf("%d", msg.Partition)

				k.ch <- &signal
			}
		}
	}()

	return k.ch, nil
}

// GetLag returns the consumer lag for monitoring
func (k *KafkaSignalIngester) GetLag() int64 {
	return k.reader.Lag()
}
