package kafka

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"go.uber.org/zap"
)

func TestDefaultPublishConfig(t *testing.T) {
	tests := []struct {
		name     string
		useCase  string
		expected PublishConfig
	}{
		{
			name:    "Producer use case",
			useCase: "producer",
			expected: PublishConfig{
				Async:        true,
				BatchSize:    1,
				BatchTimeout: 0,
			},
		},
		{
			name:    "Consumer use case",
			useCase: "consumer",
			expected: PublishConfig{
				Async:        true,
				BatchSize:    100,
				BatchTimeout: 10 * time.Millisecond,
			},
		},
		{
			name:    "Dead letter use case",
			useCase: "dead-letter",
			expected: PublishConfig{
				Async:        false,
				BatchSize:    1,
				BatchTimeout: 0,
			},
		},
		{
			name:    "Unknown use case",
			useCase: "unknown",
			expected: PublishConfig{
				Async:        true,
				BatchSize:    1,
				BatchTimeout: 0,
			},
		},
		{
			name:    "Empty use case",
			useCase: "",
			expected: PublishConfig{
				Async:        true,
				BatchSize:    1,
				BatchTimeout: 0,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := DefaultPublishConfig(tt.useCase)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestPublishConfig_Validation(t *testing.T) {
	t.Run("Valid producer config", func(t *testing.T) {
		config := PublishConfig{
			Async:        true,
			BatchSize:    1,
			BatchTimeout: 0,
		}

		assert.True(t, config.Async)
		assert.Equal(t, 1, config.BatchSize)
		assert.Equal(t, time.Duration(0), config.BatchTimeout)
	})

	t.Run("Valid consumer config", func(t *testing.T) {
		config := PublishConfig{
			Async:        true,
			BatchSize:    100,
			BatchTimeout: 10 * time.Millisecond,
		}

		assert.True(t, config.Async)
		assert.Equal(t, 100, config.BatchSize)
		assert.Equal(t, 10*time.Millisecond, config.BatchTimeout)
	})

	t.Run("Valid dead letter config", func(t *testing.T) {
		config := PublishConfig{
			Async:        false,
			BatchSize:    1,
			BatchTimeout: 0,
		}

		assert.False(t, config.Async)
		assert.Equal(t, 1, config.BatchSize)
		assert.Equal(t, time.Duration(0), config.BatchTimeout)
	})

	t.Run("Edge case batch size", func(t *testing.T) {
		config := PublishConfig{
			Async:        true,
			BatchSize:    0,
			BatchTimeout: 0,
		}

		assert.Equal(t, 0, config.BatchSize)
	})

	t.Run("Large batch size", func(t *testing.T) {
		config := PublishConfig{
			Async:        true,
			BatchSize:    10000,
			BatchTimeout: 0,
		}

		assert.Equal(t, 10000, config.BatchSize)
	})

	t.Run("Long batch timeout", func(t *testing.T) {
		config := PublishConfig{
			Async:        true,
			BatchSize:    1,
			BatchTimeout: 1 * time.Hour,
		}

		assert.Equal(t, 1*time.Hour, config.BatchTimeout)
	})
}

func TestNewPausableConsumer(t *testing.T) {
	logger := zap.NewNop()
	processor := func(ctx context.Context, data []byte) error { return nil }
	broker := "localhost:9092"
	topic := "test-topic"
	groupID := "test-group"

	consumer := NewPausableConsumer(processor, broker, topic, groupID, logger)

	assert.NotNil(t, consumer)
	assert.NotNil(t, consumer.processor) // Can't compare functions directly
	assert.Equal(t, broker, consumer.broker)
	assert.Equal(t, topic, consumer.topic)
	assert.Equal(t, groupID, consumer.groupID)
	assert.Equal(t, logger, consumer.logger)
	assert.NotNil(t, consumer.pauseChan)
	assert.False(t, consumer.isPaused)
	assert.Nil(t, consumer.circuitBreaker)
}

func TestPausableConsumer_SetCircuitBreaker(t *testing.T) {
	logger := zap.NewNop()
	processor := func(ctx context.Context, data []byte) error { return nil }
	consumer := NewPausableConsumer(processor, "localhost:9092", "test", "group", logger)

	// Mock circuit breaker
	mockCB := &mockCircuitBreaker{}

	consumer.SetCircuitBreaker(mockCB)
	assert.Equal(t, mockCB, consumer.circuitBreaker)
}

func TestPausableConsumer_SetPaused(t *testing.T) {
	logger := zap.NewNop()
	processor := func(ctx context.Context, data []byte) error { return nil }
	consumer := NewPausableConsumer(processor, "localhost:9092", "test", "group", logger)

	t.Run("Set paused to true", func(t *testing.T) {
		consumer.SetPaused(true)
		assert.True(t, consumer.IsPaused())
	})

	t.Run("Set paused to false", func(t *testing.T) {
		consumer.SetPaused(false)
		assert.False(t, consumer.IsPaused())
	})

	t.Run("Toggle paused state", func(t *testing.T) {
		consumer.SetPaused(true)
		assert.True(t, consumer.IsPaused())

		consumer.SetPaused(false)
		assert.False(t, consumer.IsPaused())
	})
}

func TestPausableConsumer_IsPaused(t *testing.T) {
	logger := zap.NewNop()
	processor := func(ctx context.Context, data []byte) error { return nil }
	consumer := NewPausableConsumer(processor, "localhost:9092", "test", "group", logger)

	t.Run("Initial state is not paused", func(t *testing.T) {
		assert.False(t, consumer.IsPaused())
	})

	t.Run("After setting paused to true", func(t *testing.T) {
		consumer.SetPaused(true)
		assert.True(t, consumer.IsPaused())
	})

	t.Run("After setting paused to false", func(t *testing.T) {
		consumer.SetPaused(false)
		assert.False(t, consumer.IsPaused())
	})
}

func TestPausableConsumer_ConcurrentAccess(t *testing.T) {
	logger := zap.NewNop()
	processor := func(ctx context.Context, data []byte) error { return nil }
	consumer := NewPausableConsumer(processor, "localhost:9092", "test", "group", logger)

	// Test concurrent access to SetPaused and IsPaused
	done := make(chan bool, 10)

	for i := 0; i < 10; i++ {
		go func(i int) {
			if i%2 == 0 {
				consumer.SetPaused(true)
			} else {
				consumer.SetPaused(false)
			}
			_ = consumer.IsPaused()
			done <- true
		}(i)
	}

	// Wait for all goroutines to complete
	for i := 0; i < 10; i++ {
		<-done
	}

	// Final state should be consistent
	assert.NotPanics(t, func() { consumer.IsPaused() })
}

func TestPausableConsumer_EdgeCases(t *testing.T) {
	logger := zap.NewNop()
	processor := func(ctx context.Context, data []byte) error { return nil }

	t.Run("Empty broker", func(t *testing.T) {
		consumer := NewPausableConsumer(processor, "", "test", "group", logger)
		assert.Equal(t, "", consumer.broker)
	})

	t.Run("Empty topic", func(t *testing.T) {
		consumer := NewPausableConsumer(processor, "localhost:9092", "", "group", logger)
		assert.Equal(t, "", consumer.topic)
	})

	t.Run("Empty group ID", func(t *testing.T) {
		consumer := NewPausableConsumer(processor, "localhost:9092", "test", "", logger)
		assert.Equal(t, "", consumer.groupID)
	})

	t.Run("Nil processor", func(t *testing.T) {
		consumer := NewPausableConsumer(nil, "localhost:9092", "test", "group", logger)
		assert.Nil(t, consumer.processor)
	})

	t.Run("Nil logger", func(t *testing.T) {
		consumer := NewPausableConsumer(processor, "localhost:9092", "test", "group", nil)
		assert.Nil(t, consumer.logger)
	})
}

func TestPausableConsumer_Configuration(t *testing.T) {
	logger := zap.NewNop()
	processor := func(ctx context.Context, data []byte) error { return nil }

	tests := []struct {
		name     string
		broker   string
		topic    string
		groupID  string
		expected struct {
			broker  string
			topic   string
			groupID string
		}
	}{
		{
			name:    "Standard configuration",
			broker:  "localhost:9092",
			topic:   "raw-comments",
			groupID: "consumer-group",
			expected: struct {
				broker  string
				topic   string
				groupID string
			}{
				broker:  "localhost:9092",
				topic:   "raw-comments",
				groupID: "consumer-group",
			},
		},
		{
			name:    "Custom broker",
			broker:  "kafka.example.com:9092",
			topic:   "test-topic",
			groupID: "test-group",
			expected: struct {
				broker  string
				topic   string
				groupID string
			}{
				broker:  "kafka.example.com:9092",
				topic:   "test-topic",
				groupID: "test-group",
			},
		},
		{
			name:    "Special characters in topic",
			broker:  "localhost:9092",
			topic:   "test-topic-123",
			groupID: "group-123",
			expected: struct {
				broker  string
				topic   string
				groupID string
			}{
				broker:  "localhost:9092",
				topic:   "test-topic-123",
				groupID: "group-123",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			consumer := NewPausableConsumer(processor, tt.broker, tt.topic, tt.groupID, logger)

			assert.Equal(t, tt.expected.broker, consumer.broker)
			assert.Equal(t, tt.expected.topic, consumer.topic)
			assert.Equal(t, tt.expected.groupID, consumer.groupID)
		})
	}
}

func TestPausableConsumer_StateManagement(t *testing.T) {
	logger := zap.NewNop()
	processor := func(ctx context.Context, data []byte) error { return nil }
	consumer := NewPausableConsumer(processor, "localhost:9092", "test", "group", logger)

	t.Run("Initial state", func(t *testing.T) {
		assert.False(t, consumer.isPaused)
		assert.NotNil(t, consumer.pauseChan)
		assert.Nil(t, consumer.circuitBreaker)
	})

	t.Run("After setting circuit breaker", func(t *testing.T) {
		mockCB := &mockCircuitBreaker{}
		consumer.SetCircuitBreaker(mockCB)
		assert.Equal(t, mockCB, consumer.circuitBreaker)
	})

	t.Run("After pausing", func(t *testing.T) {
		consumer.SetPaused(true)
		assert.True(t, consumer.isPaused)
	})

	t.Run("After resuming", func(t *testing.T) {
		consumer.SetPaused(false)
		assert.False(t, consumer.isPaused)
	})
}

func TestPausableConsumer_ThreadSafety(t *testing.T) {
	logger := zap.NewNop()
	processor := func(ctx context.Context, data []byte) error { return nil }
	consumer := NewPausableConsumer(processor, "localhost:9092", "test", "group", logger)

	// Test concurrent access to pause state
	done := make(chan bool, 20)

	// Start multiple goroutines that modify and read the pause state
	for i := 0; i < 20; i++ {
		go func(i int) {
			if i%3 == 0 {
				consumer.SetPaused(true)
			} else if i%3 == 1 {
				consumer.SetPaused(false)
			} else {
				_ = consumer.IsPaused()
			}
			done <- true
		}(i)
	}

	// Wait for all goroutines to complete
	for i := 0; i < 20; i++ {
		<-done
	}

	// The consumer should still be in a consistent state
	assert.NotPanics(t, func() { consumer.IsPaused() })
}

// Mock circuit breaker for testing
type mockCircuitBreaker struct {
	isOpen bool
}

func (m *mockCircuitBreaker) IsCircuitBreakerOpen() bool {
	return m.isOpen
}

func (m *mockCircuitBreaker) SetOpen(open bool) {
	m.isOpen = open
}

func TestMockCircuitBreaker(t *testing.T) {
	mockCB := &mockCircuitBreaker{}

	t.Run("Initial state is closed", func(t *testing.T) {
		assert.False(t, mockCB.IsCircuitBreakerOpen())
	})

	t.Run("After setting to open", func(t *testing.T) {
		mockCB.SetOpen(true)
		assert.True(t, mockCB.IsCircuitBreakerOpen())
	})

	t.Run("After setting to closed", func(t *testing.T) {
		mockCB.SetOpen(false)
		assert.False(t, mockCB.IsCircuitBreakerOpen())
	})
}

func TestPausableConsumer_WithCircuitBreaker(t *testing.T) {
	logger := zap.NewNop()
	processor := func(ctx context.Context, data []byte) error { return nil }
	consumer := NewPausableConsumer(processor, "localhost:9092", "test", "group", logger)
	mockCB := &mockCircuitBreaker{}

	consumer.SetCircuitBreaker(mockCB)

	t.Run("Circuit breaker closed", func(t *testing.T) {
		mockCB.SetOpen(false)
		assert.False(t, consumer.circuitBreaker.IsCircuitBreakerOpen())
	})

	t.Run("Circuit breaker open", func(t *testing.T) {
		mockCB.SetOpen(true)
		assert.True(t, consumer.circuitBreaker.IsCircuitBreakerOpen())
	})
}

func TestPausableConsumer_ConfigurationValidation(t *testing.T) {
	logger := zap.NewNop()
	processor := func(ctx context.Context, data []byte) error { return nil }

	t.Run("Valid configuration", func(t *testing.T) {
		consumer := NewPausableConsumer(processor, "localhost:9092", "test-topic", "test-group", logger)

		assert.NotNil(t, consumer)
		assert.Equal(t, "localhost:9092", consumer.broker)
		assert.Equal(t, "test-topic", consumer.topic)
		assert.Equal(t, "test-group", consumer.groupID)
		assert.NotNil(t, consumer.processor) // Can't compare functions directly
		assert.Equal(t, logger, consumer.logger)
	})

	t.Run("Configuration with special characters", func(t *testing.T) {
		consumer := NewPausableConsumer(processor, "kafka-cluster:9092", "topic-name_123", "group-name_456", logger)

		assert.Equal(t, "kafka-cluster:9092", consumer.broker)
		assert.Equal(t, "topic-name_123", consumer.topic)
		assert.Equal(t, "group-name_456", consumer.groupID)
	})
}

func TestPausableConsumer_ErrorHandling(t *testing.T) {
	logger := zap.NewNop()

	t.Run("Nil processor function", func(t *testing.T) {
		consumer := NewPausableConsumer(nil, "localhost:9092", "test", "group", logger)
		assert.Nil(t, consumer.processor)
	})

	t.Run("Nil logger", func(t *testing.T) {
		processor := func(ctx context.Context, data []byte) error { return nil }
		consumer := NewPausableConsumer(processor, "localhost:9092", "test", "group", nil)
		assert.Nil(t, consumer.logger)
	})
}

func TestPausableConsumer_StateTransitions(t *testing.T) {
	logger := zap.NewNop()
	processor := func(ctx context.Context, data []byte) error { return nil }
	consumer := NewPausableConsumer(processor, "localhost:9092", "test", "group", logger)

	t.Run("Initial to paused", func(t *testing.T) {
		assert.False(t, consumer.IsPaused())
		consumer.SetPaused(true)
		assert.True(t, consumer.IsPaused())
	})

	t.Run("Paused to resumed", func(t *testing.T) {
		consumer.SetPaused(true)
		assert.True(t, consumer.IsPaused())
		consumer.SetPaused(false)
		assert.False(t, consumer.IsPaused())
	})

	t.Run("Multiple state changes", func(t *testing.T) {
		consumer.SetPaused(true)
		assert.True(t, consumer.IsPaused())

		consumer.SetPaused(false)
		assert.False(t, consumer.IsPaused())

		consumer.SetPaused(true)
		assert.True(t, consumer.IsPaused())

		consumer.SetPaused(false)
		assert.False(t, consumer.IsPaused())
	})
}
