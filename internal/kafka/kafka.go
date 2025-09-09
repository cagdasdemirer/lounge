package kafka

import (
	"context"
	"encoding/json"
	"strconv"
	"time"

	"github.com/segmentio/kafka-go"
	"go.uber.org/zap"
)

func EnsureTopic(broker, topic string, numPartitions, replicationFactor int, retentionMs int, compression string, logger *zap.Logger) error {
	conn, err := kafka.Dial("tcp", broker)
	if err != nil {
		logger.Error("dial broker failed", zap.String("broker", broker), zap.Error(err))
		return err
	}
	defer conn.Close()

	// check existing partitions for topic
	partitions, err := conn.ReadPartitions()
	if err == nil {
		for _, p := range partitions {
			if p.Topic == topic {
				logger.Info("topic already exists", zap.String("topic", topic))
				return nil
			}
		}
	}

	// create topic
	tc := kafka.TopicConfig{
		Topic:             topic,
		NumPartitions:     numPartitions,
		ReplicationFactor: replicationFactor,
		ConfigEntries: []kafka.ConfigEntry{
			{ConfigName: "retention.ms", ConfigValue: strconv.Itoa(retentionMs)},
			{ConfigName: "compression.type", ConfigValue: compression},
		},
	}

	if err := conn.CreateTopics(tc); err != nil {
		logger.Error("create topic failed", zap.String("topic", topic), zap.Error(err))
		return err
	}

	logger.Info("topic created", zap.String("topic", topic),
		zap.Int("partitions", numPartitions),
		zap.Int("replication", replicationFactor),
		zap.Int("retention_ms", retentionMs),
		zap.String("compression", compression),
	)
	return nil
}

// PublishConfig defines configuration for Kafka publishing
type PublishConfig struct {
	Async        bool
	BatchSize    int
	BatchTimeout time.Duration
}

// DefaultPublishConfig returns default configuration for different use cases
func DefaultPublishConfig(useCase string) PublishConfig {
	switch useCase {
	case "producer":
		return PublishConfig{
			Async:        true,
			BatchSize:    1,
			BatchTimeout: 0,
		}
	case "consumer":
		return PublishConfig{
			Async:        true,
			BatchSize:    100,
			BatchTimeout: 10 * time.Millisecond,
		}
	case "dead-letter":
		return PublishConfig{
			Async:        false, // Sync writes for reliability
			BatchSize:    1,
			BatchTimeout: 0,
		}
	default:
		return PublishConfig{
			Async:        true,
			BatchSize:    1,
			BatchTimeout: 0,
		}
	}
}

// PublishMessage publishes a message to Kafka with configurable settings
func PublishMessage(ctx context.Context, broker, topic string, message interface{}, config PublishConfig, logger *zap.Logger) error {
	writer := &kafka.Writer{
		Addr:         kafka.TCP(broker),
		Topic:        topic,
		Balancer:     &kafka.LeastBytes{},
		BatchSize:    config.BatchSize,
		BatchTimeout: config.BatchTimeout,
		Async:        config.Async,
	}
	defer writer.Close()

	// Marshal message to JSON
	jsonData, err := json.Marshal(message)
	if err != nil {
		logger.Error("Failed to marshal message", zap.Error(err))
		return err
	}

	// Create Kafka message
	kafkaMsg := kafka.Message{
		Key:   []byte(time.Now().Format(time.RFC3339)),
		Value: jsonData,
		Time:  time.Now(),
	}

	// Add headers for dead letter messages (when async is false for reliability)
	if !config.Async {
		kafkaMsg.Headers = []kafka.Header{
			{Key: "published_at", Value: []byte(time.Now().Format(time.RFC3339))},
		}
	}

	// Publish message
	if err := writer.WriteMessages(ctx, kafkaMsg); err != nil {
		logger.Error("Failed to publish message", zap.Error(err))
		return err
	}

	logger.Debug("Message published successfully", zap.String("topic", topic))
	return nil
}

// PublishMessageAsync publishes a message asynchronously (for producer)
func PublishMessageAsync(broker, topic string, message interface{}, logger *zap.Logger) <-chan error {
	errChan := make(chan error, 1)

	go func() {
		config := DefaultPublishConfig("producer")
		err := PublishMessage(context.Background(), broker, topic, message, config, logger)
		errChan <- err
	}()

	return errChan
}