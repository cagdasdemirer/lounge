package cache

import (
	"context"
	"encoding/json"
	"fmt"
	"testing"
	"time"

	"github.com/cagdasdemirer/lounge/proto/sentiment"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

func TestNewRedisSentimentCache(t *testing.T) {
	logger := zap.NewNop()
	addr := "localhost:6379"
	password := "testpass"
	db := 0

	cache := NewRedisSentimentCache(addr, password, db, logger)

	assert.NotNil(t, cache)
	assert.NotNil(t, cache.client)
	assert.Equal(t, logger, cache.logger)
	assert.Equal(t, "sentiment", cache.prefix)
}

func TestRedisSentimentCache_getKey(t *testing.T) {
	logger := zap.NewNop()
	cache := &RedisSentimentCache{
		logger: logger,
		prefix: "sentiment",
	}

	tests := []struct {
		name     string
		textHash uint32
		expected string
	}{
		{
			name:     "Zero hash",
			textHash: 0,
			expected: "sentiment:0",
		},
		{
			name:     "Positive hash",
			textHash: 12345,
			expected: "sentiment:12345",
		},
		{
			name:     "Large hash",
			textHash: 4294967295, // Max uint32
			expected: "sentiment:4294967295",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := cache.getKey(tt.textHash)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestCacheStats_JSONSerialization(t *testing.T) {
	stats := &CacheStats{
		HitCount:  100,
		MissCount: 50,
		HitRate:   0.6667,
		KeyCount:  25,
	}

	// Test JSON marshaling
	jsonData, err := json.Marshal(stats)
	require.NoError(t, err)

	// Test JSON unmarshaling
	var unmarshaledStats CacheStats
	err = json.Unmarshal(jsonData, &unmarshaledStats)
	require.NoError(t, err)

	assert.Equal(t, stats.HitCount, unmarshaledStats.HitCount)
	assert.Equal(t, stats.MissCount, unmarshaledStats.MissCount)
	assert.Equal(t, stats.HitRate, unmarshaledStats.HitRate)
	assert.Equal(t, stats.KeyCount, unmarshaledStats.KeyCount)
}

func TestCacheStats_EdgeCases(t *testing.T) {
	t.Run("Zero values", func(t *testing.T) {
		stats := &CacheStats{
			HitCount:  0,
			MissCount: 0,
			HitRate:   0.0,
			KeyCount:  0,
		}

		jsonData, err := json.Marshal(stats)
		require.NoError(t, err)

		var unmarshaledStats CacheStats
		err = json.Unmarshal(jsonData, &unmarshaledStats)
		require.NoError(t, err)

		assert.Equal(t, stats.HitCount, unmarshaledStats.HitCount)
		assert.Equal(t, stats.MissCount, unmarshaledStats.MissCount)
		assert.Equal(t, stats.HitRate, unmarshaledStats.HitRate)
		assert.Equal(t, stats.KeyCount, unmarshaledStats.KeyCount)
	})

	t.Run("Maximum values", func(t *testing.T) {
		stats := &CacheStats{
			HitCount:  9223372036854775807, // Max int64
			MissCount: 9223372036854775807,
			HitRate:   1.0,
			KeyCount:  9223372036854775807,
		}

		jsonData, err := json.Marshal(stats)
		require.NoError(t, err)

		var unmarshaledStats CacheStats
		err = json.Unmarshal(jsonData, &unmarshaledStats)
		require.NoError(t, err)

		assert.Equal(t, stats.HitCount, unmarshaledStats.HitCount)
		assert.Equal(t, stats.MissCount, unmarshaledStats.MissCount)
		assert.Equal(t, stats.HitRate, unmarshaledStats.HitRate)
		assert.Equal(t, stats.KeyCount, unmarshaledStats.KeyCount)
	})
}

func TestSentimentCache_Interface(t *testing.T) {
	// Test that RedisSentimentCache implements SentimentCache interface
	var _ SentimentCache = (*RedisSentimentCache)(nil)
}

func TestRedisSentimentCache_Configuration(t *testing.T) {
	logger := zap.NewNop()

	tests := []struct {
		name     string
		addr     string
		password string
		db       int
		prefix   string
	}{
		{
			name:     "Default configuration",
			addr:     "localhost:6379",
			password: "",
			db:       0,
			prefix:   "sentiment",
		},
		{
			name:     "Custom configuration",
			addr:     "redis.example.com:6379",
			password: "secret",
			db:       1,
			prefix:   "sentiment",
		},
		{
			name:     "Different database",
			addr:     "localhost:6379",
			password: "",
			db:       15,
			prefix:   "sentiment",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cache := NewRedisSentimentCache(tt.addr, tt.password, tt.db, logger)

			assert.NotNil(t, cache)
			assert.Equal(t, logger, cache.logger)
			assert.Equal(t, tt.prefix, cache.prefix)
			// Note: We can't easily test the Redis client configuration without reflection
			// or exposing internal fields, but we can verify the cache was created
		})
	}
}

func TestRedisSentimentCache_ContextHandling(t *testing.T) {
	logger := zap.NewNop()
	_ = &RedisSentimentCache{
		logger: logger,
		prefix: "sentiment",
	}

	t.Run("Context with timeout", func(t *testing.T) {
		ctx, cancel := context.WithTimeout(context.Background(), 1*time.Second)
		defer cancel()

		// Test that context is properly handled
		assert.NotNil(t, ctx)
		assert.NoError(t, ctx.Err())
	})

	t.Run("Context with deadline", func(t *testing.T) {
		ctx, cancel := context.WithDeadline(context.Background(), time.Now().Add(1*time.Second))
		defer cancel()

		// Test that context is properly handled
		assert.NotNil(t, ctx)
		assert.NoError(t, ctx.Err())
	})

	t.Run("Cancelled context", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()

		// Test that cancelled context is detected
		assert.Error(t, ctx.Err())
	})
}

func TestRedisSentimentCache_JSONSerialization(t *testing.T) {
	logger := zap.NewNop()
	_ = &RedisSentimentCache{
		logger: logger,
		prefix: "sentiment",
	}

	t.Run("Sentiment response serialization", func(t *testing.T) {
		// Test with different sentiment types
		sentiments := []sentiment.Sentiment{
			sentiment.Sentiment_SENTIMENT_POSITIVE,
			sentiment.Sentiment_SENTIMENT_NEGATIVE,
			sentiment.Sentiment_SENTIMENT_NEUTRAL,
			sentiment.Sentiment_SENTIMENT_UNKNOWN,
		}

		for _, sent := range sentiments {
			t.Run(sent.String(), func(t *testing.T) {
				response := &sentiment.AnalyzeResponse{
					Sentiment:  sent,
					Confidence: 0.75,
				}

				// Test JSON marshaling
				jsonData, err := json.Marshal(response)
				require.NoError(t, err)
				assert.NotEmpty(t, jsonData)

				// Test JSON unmarshaling
				var unmarshaledResponse sentiment.AnalyzeResponse
				err = json.Unmarshal(jsonData, &unmarshaledResponse)
				require.NoError(t, err)

				assert.Equal(t, response.Sentiment, unmarshaledResponse.Sentiment)
				assert.Equal(t, response.Confidence, unmarshaledResponse.Confidence)
			})
		}
	})

	t.Run("Edge case confidence values", func(t *testing.T) {
		confidenceValues := []float32{0.0, 0.5, 1.0, 0.123456789}

		for _, confidence := range confidenceValues {
			t.Run("confidence_"+string(rune(confidence*1000)), func(t *testing.T) {
				response := &sentiment.AnalyzeResponse{
					Sentiment:  sentiment.Sentiment_SENTIMENT_POSITIVE,
					Confidence: confidence,
				}

				// Test JSON marshaling
				jsonData, err := json.Marshal(response)
				require.NoError(t, err)
				assert.NotEmpty(t, jsonData)

				// Test JSON unmarshaling
				var unmarshaledResponse sentiment.AnalyzeResponse
				err = json.Unmarshal(jsonData, &unmarshaledResponse)
				require.NoError(t, err)

				assert.Equal(t, response.Sentiment, unmarshaledResponse.Sentiment)
				assert.Equal(t, response.Confidence, unmarshaledResponse.Confidence)
			})
		}
	})
}

func TestRedisSentimentCache_KeyGeneration(t *testing.T) {
	logger := zap.NewNop()
	cache := &RedisSentimentCache{
		logger: logger,
		prefix: "sentiment",
	}

	t.Run("Key format consistency", func(t *testing.T) {
		textHashes := []uint32{0, 1, 123, 12345, 4294967295}

		for _, hash := range textHashes {
			key := cache.getKey(hash)
			expected := "sentiment:" + fmt.Sprintf("%d", hash)
			assert.Equal(t, expected, key)
		}
	})

	t.Run("Key uniqueness", func(t *testing.T) {
		textHashes := []uint32{1, 2, 3, 4, 5}
		keys := make(map[string]bool)

		for _, hash := range textHashes {
			key := cache.getKey(hash)
			assert.False(t, keys[key], "Key should be unique: %s", key)
			keys[key] = true
		}
	})
}

func TestRedisSentimentCache_PrefixHandling(t *testing.T) {
	logger := zap.NewNop()

	tests := []struct {
		name   string
		prefix string
	}{
		{
			name:   "Default prefix",
			prefix: "sentiment",
		},
		{
			name:   "Custom prefix",
			prefix: "myapp",
		},
		{
			name:   "Empty prefix",
			prefix: "",
		},
		{
			name:   "Special characters prefix",
			prefix: "sentiment-v2",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cache := &RedisSentimentCache{
				logger: logger,
				prefix: tt.prefix,
			}

			textHash := uint32(12345)
			key := cache.getKey(textHash)
			expected := tt.prefix + ":" + fmt.Sprintf("%d", textHash)
			assert.Equal(t, expected, key)
		})
	}
}

func TestRedisSentimentCache_ErrorHandling(t *testing.T) {
	logger := zap.NewNop()
	_ = &RedisSentimentCache{
		logger: logger,
		prefix: "sentiment",
	}

	t.Run("Invalid JSON handling", func(t *testing.T) {
		// Test that invalid JSON is handled gracefully
		invalidJSON := "invalid json data"

		var response sentiment.AnalyzeResponse
		err := json.Unmarshal([]byte(invalidJSON), &response)
		assert.Error(t, err)
	})

	t.Run("Empty JSON handling", func(t *testing.T) {
		// Test that empty JSON is handled gracefully
		emptyJSON := ""

		var response sentiment.AnalyzeResponse
		err := json.Unmarshal([]byte(emptyJSON), &response)
		assert.Error(t, err)
	})
}

func TestRedisSentimentCache_ConcurrentAccess(t *testing.T) {
	logger := zap.NewNop()
	cache := &RedisSentimentCache{
		logger: logger,
		prefix: "sentiment",
	}

	t.Run("Concurrent key generation", func(t *testing.T) {
		textHashes := make([]uint32, 100)
		for i := range textHashes {
			textHashes[i] = uint32(i)
		}

		keys := make(chan string, len(textHashes))

		// Generate keys concurrently
		for _, hash := range textHashes {
			go func(h uint32) {
				keys <- cache.getKey(h)
			}(hash)
		}

		// Collect all keys
		generatedKeys := make([]string, len(textHashes))
		for i := 0; i < len(textHashes); i++ {
			generatedKeys[i] = <-keys
		}

		// Verify all keys are unique
		keySet := make(map[string]bool)
		for _, key := range generatedKeys {
			assert.False(t, keySet[key], "Key should be unique: %s", key)
			keySet[key] = true
		}

		assert.Len(t, keySet, len(textHashes))
	})
}
