package cache

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/cagdasdemirer/lounge/proto/sentiment"
	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
)

// SentimentCache defines the interface for sentiment analysis caching
type SentimentCache interface {
	Get(ctx context.Context, textHash uint32) (*sentiment.AnalyzeResponse, error)
	Set(ctx context.Context, textHash uint32, response *sentiment.AnalyzeResponse, ttl time.Duration) error
	Delete(ctx context.Context, textHash uint32) error
	GetStats(ctx context.Context) (*CacheStats, error)
	Close() error
}

// CacheStats contains cache performance statistics
type CacheStats struct {
	HitCount  int64   `json:"hit_count"`
	MissCount int64   `json:"miss_count"`
	HitRate   float64 `json:"hit_rate"`
	KeyCount  int64   `json:"key_count"`
}

// RedisSentimentCache implements SentimentCache using Redis
type RedisSentimentCache struct {
	client *redis.Client
	logger *zap.Logger
	prefix string
}

// NewRedisSentimentCache creates a new Redis-based sentiment cache
func NewRedisSentimentCache(addr, password string, db int, logger *zap.Logger) *RedisSentimentCache {
	client := redis.NewClient(&redis.Options{
		Addr:     addr,
		Password: password,
		DB:       db,
	})

	return &RedisSentimentCache{
		client: client,
		logger: logger,
		prefix: "sentiment",
	}
}

// Get retrieves a cached sentiment analysis result
func (c *RedisSentimentCache) Get(ctx context.Context, textHash uint32) (*sentiment.AnalyzeResponse, error) {
	key := c.getKey(textHash)

	val, err := c.client.Get(ctx, key).Result()
	if err != nil {
		if err == redis.Nil {
			// Cache miss - this is expected, not an error
			return nil, nil
		}
		c.logger.Error("Failed to get from Redis cache",
			zap.Uint32("text_hash", textHash),
			zap.String("key", key),
			zap.Error(err))
		return nil, err
	}

	// Deserialize the cached response
	var response sentiment.AnalyzeResponse
	if err := json.Unmarshal([]byte(val), &response); err != nil {
		c.logger.Error("Failed to deserialize cached sentiment response",
			zap.Uint32("text_hash", textHash),
			zap.String("key", key),
			zap.Error(err))
		return nil, err
	}

	c.logger.Debug("Cache hit for sentiment analysis",
		zap.Uint32("text_hash", textHash),
		zap.String("sentiment", response.Sentiment.String()),
		zap.Float32("confidence", response.Confidence))

	return &response, nil
}

// Set stores a sentiment analysis result in the cache
func (c *RedisSentimentCache) Set(ctx context.Context, textHash uint32, response *sentiment.AnalyzeResponse, ttl time.Duration) error {
	key := c.getKey(textHash)

	// Serialize the response
	data, err := json.Marshal(response)
	if err != nil {
		c.logger.Error("Failed to serialize sentiment response for caching",
			zap.Uint32("text_hash", textHash),
			zap.Error(err))
		return err
	}

	// Store in Redis with TTL
	if err := c.client.Set(ctx, key, data, ttl).Err(); err != nil {
		c.logger.Error("Failed to set Redis cache",
			zap.Uint32("text_hash", textHash),
			zap.String("key", key),
			zap.Duration("ttl", ttl),
			zap.Error(err))
		return err
	}

	c.logger.Debug("Cached sentiment analysis result",
		zap.Uint32("text_hash", textHash),
		zap.String("sentiment", response.Sentiment.String()),
		zap.Float32("confidence", response.Confidence),
		zap.Duration("ttl", ttl))

	return nil
}

// Delete removes a cached sentiment analysis result
func (c *RedisSentimentCache) Delete(ctx context.Context, textHash uint32) error {
	key := c.getKey(textHash)

	if err := c.client.Del(ctx, key).Err(); err != nil {
		c.logger.Error("Failed to delete from Redis cache",
			zap.Uint32("text_hash", textHash),
			zap.String("key", key),
			zap.Error(err))
		return err
	}

	c.logger.Debug("Deleted cached sentiment analysis result",
		zap.Uint32("text_hash", textHash))

	return nil
}

// GetStats retrieves cache performance statistics
func (c *RedisSentimentCache) GetStats(ctx context.Context) (*CacheStats, error) {
	// Get all keys with our prefix
	pattern := c.prefix + ":*"
	keys, err := c.client.Keys(ctx, pattern).Result()
	if err != nil {
		c.logger.Error("Failed to get cache keys for stats", zap.Error(err))
		return nil, err
	}

	// For now, return basic stats
	// In a production system, you might want to track hit/miss counts separately
	stats := &CacheStats{
		KeyCount: int64(len(keys)),
		// HitRate would need to be tracked separately with counters
	}

	return stats, nil
}

// Close closes the Redis connection
func (c *RedisSentimentCache) Close() error {
	return c.client.Close()
}

// getKey generates a cache key for the given text hash
func (c *RedisSentimentCache) getKey(textHash uint32) string {
	return fmt.Sprintf("%s:%d", c.prefix, textHash)
}

// TestConnection tests the Redis connection
func (c *RedisSentimentCache) TestConnection(ctx context.Context) error {
	_, err := c.client.Ping(ctx).Result()
	if err != nil {
		c.logger.Error("Redis connection test failed", zap.Error(err))
		return err
	}

	c.logger.Info("Redis connection test successful")
	return nil
}
