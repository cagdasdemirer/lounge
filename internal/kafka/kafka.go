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

func ConsumeMessages(ctx context.Context, broker, topic, groupID string, logger *zap.Logger, messageHandler func(context.Context, []byte) error) error {
	reader := kafka.NewReader(kafka.ReaderConfig{
		Brokers:  []string{broker},
		Topic:    topic,
		GroupID:  groupID,
		MinBytes: 10e3, // 10KB
		MaxBytes: 10e6, // 10MB
	})
	defer reader.Close()

	// Semaphore to limit concurrent message processing
	semaphore := make(chan struct{}, 100) // Max 100 concurrent messages

	logger.Info("Starting Kafka consumer",
		zap.String("broker", broker),
		zap.String("topic", topic),
		zap.String("group_id", groupID),
		zap.Int("max_concurrent", 100))

	for {
		select {
		case <-ctx.Done():
			logger.Info("Kafka consumer stopping due to context cancellation")
			return ctx.Err()
		default:
			msg, err := reader.ReadMessage(ctx)
			if err != nil {
				if ctx.Err() != nil {
					logger.Info("Kafka consumer stopped due to context cancellation")
					return ctx.Err()
				}
				logger.Error("read message failed", zap.Error(err))
				continue
			}

			// Acquire semaphore (blocks if at capacity)
			semaphore <- struct{}{}

			// Process message in goroutine for async processing
			go func(msg kafka.Message) {
				defer func() { <-semaphore }() // Release semaphore when done

				if err := messageHandler(ctx, msg.Value); err != nil {
					logger.Error("handle message failed",
						zap.Error(err),
						zap.Int("partition", msg.Partition),
						zap.Int64("offset", msg.Offset))
				} else {
					logger.Debug("message processed successfully",
						zap.String("topic", topic),
						zap.Int("partition", msg.Partition),
						zap.Int64("offset", msg.Offset))
				}
			}(msg)
		}
	}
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

func PublishProcessedComment(ctx context.Context, broker, topic string, comment interface{}, logger *zap.Logger) error {
	config := DefaultPublishConfig("consumer")
	return PublishMessage(ctx, broker, topic, comment, config, logger)
}

func PublishToDeadLetter(ctx context.Context, broker, topic string, errorData interface{}, originalMessage []byte, logger *zap.Logger) error {
	// Create dead letter message
	deadLetterMessage := map[string]interface{}{
		"error":            errorData,
		"original_message": string(originalMessage),
		"failed_at":        time.Now().UTC(),
	}

	config := DefaultPublishConfig("dead-letter")
	return PublishMessage(ctx, broker, topic, deadLetterMessage, config, logger)
}
