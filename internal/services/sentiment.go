package services

import (
	"context"
	"hash/fnv"
	"math"
	"time"

	"github.com/cagdasdemirer/lounge/internal/cache"
	"github.com/cagdasdemirer/lounge/internal/metrics"
	"github.com/cagdasdemirer/lounge/proto/sentiment"
	"go.uber.org/zap"
)

type SentimentService struct {
	sentiment.UnimplementedSentimentServiceServer
	logger *zap.Logger
	cache  cache.SentimentCache
	ttl    time.Duration
	// Weights for sentiment distribution [unknown, positive, negative, neutral]
	weights [4]float32
}

func NewSentimentService(logger *zap.Logger) *SentimentService {
	return &SentimentService{
		logger: logger,
		cache:  nil,            // No cache by default
		ttl:    24 * time.Hour, // Default 24 hours
		// Default weights: [unknown=0.05, positive=0.4, negative=0.4, neutral=0.15]
		weights: [4]float32{0.05, 0.4, 0.4, 0.15},
	}
}

func NewSentimentServiceWithCache(logger *zap.Logger, cache cache.SentimentCache, ttl time.Duration) *SentimentService {
	return &SentimentService{
		logger: logger,
		cache:  cache,
		ttl:    ttl,
		// Default weights: [unknown=0.05, positive=0.4, negative=0.4, neutral=0.15]
		weights: [4]float32{0.05, 0.4, 0.4, 0.15},
	}
}

func NewSentimentServiceWithWeights(logger *zap.Logger, unknown, positive, negative, neutral float32) *SentimentService {
	// Normalize weights to sum to 1.0
	total := unknown + positive + negative + neutral
	return &SentimentService{
		logger: logger,
		weights: [4]float32{
			unknown / total,
			positive / total,
			negative / total,
			neutral / total,
		},
	}
}

func (s *SentimentService) AnalyzeSentiment(ctx context.Context, req *sentiment.AnalyzeRequest) (*sentiment.AnalyzeResponse, error) {
	// Increment total requests counter
	metrics.GetMetrics().TotalSentimentRequests.Inc()

	text := req.GetText()

	// Hash the input text for deterministic results
	hash := s.hashText(text)

	// Check cache first if available
	if s.cache != nil {
		if cached, err := s.cache.Get(ctx, hash); err != nil {
			s.logger.Warn("Cache lookup failed, proceeding with analysis",
				zap.Uint32("hash", hash),
				zap.Error(err))
			metrics.GetMetrics().TotalSentimentCacheMiss.Inc()
		} else if cached != nil {
			s.logger.Info("Cache hit for sentiment analysis",
				zap.String("text", text),
				zap.String("sentiment", cached.Sentiment.String()),
				zap.Float32("confidence", cached.Confidence),
				zap.Uint32("hash", hash))
			metrics.GetMetrics().TotalSentimentCacheHits.Inc()
			return cached, nil
		} else {
			metrics.GetMetrics().TotalSentimentCacheMiss.Inc()
		}
	}

	// Cache miss or no cache - perform analysis
	sentimentValue := s.getWeightedSentiment(hash)
	confidence := s.calculateConfidence(hash, sentimentValue)

	var sentimentType sentiment.Sentiment
	switch sentimentValue {
	case 0:
		sentimentType = sentiment.Sentiment_SENTIMENT_UNKNOWN
	case 1:
		sentimentType = sentiment.Sentiment_SENTIMENT_POSITIVE
	case 2:
		sentimentType = sentiment.Sentiment_SENTIMENT_NEGATIVE
	case 3:
		sentimentType = sentiment.Sentiment_SENTIMENT_NEUTRAL
	default:
		sentimentType = sentiment.Sentiment_SENTIMENT_UNKNOWN
	}

	response := &sentiment.AnalyzeResponse{
		Sentiment:  sentimentType,
		Confidence: confidence,
	}

	// Cache the result if cache is available
	if s.cache != nil {
		if err := s.cache.Set(ctx, hash, response, s.ttl); err != nil {
			s.logger.Warn("Failed to cache sentiment analysis result",
				zap.Uint32("hash", hash),
				zap.Error(err))
		}
	}

	s.logger.Info("Analyzed sentiment",
		zap.String("text", text),
		zap.String("sentiment", sentimentType.String()),
		zap.Float32("confidence", confidence),
		zap.Uint32("hash", hash),
		zap.Bool("cached", false))

	return response, nil
}

// hashText creates a deterministic hash from text
func (s *SentimentService) hashText(text string) uint32 {
	h := fnv.New32a()
	h.Write([]byte(text))
	return h.Sum32()
}

func (s *SentimentService) getWeightedSentiment(hash uint32) int {
	// Normalize hash to 0-1 range
	normalized := float64(hash) / float64(math.MaxUint32)

	// Find which weight bucket the normalized value falls into
	cumulative := float32(0)
	for i, weight := range s.weights {
		cumulative += weight
		if float32(normalized) <= cumulative {
			return i
		}
	}

	// Fallback to neutral if something goes wrong
	return 3
}

func (s *SentimentService) calculateConfidence(hash uint32, sentimentType int) float32 {
	// Normalize hash to 0-1 range
	normalized := float64(hash) / float64(math.MaxUint32)

	// Different confidence ranges based on sentiment type
	var minConf, maxConf float64
	switch sentimentType {
	case 0: // UNKNOWN
		minConf, maxConf = 0.0, 0.3
	case 1: // POSITIVE
		minConf, maxConf = 0.7, 0.95
	case 2: // NEGATIVE
		minConf, maxConf = 0.7, 0.95
	case 3: // NEUTRAL
		minConf, maxConf = 0.3, 0.7
	default:
		minConf, maxConf = 0.0, 0.2
	}

	// Map normalized hash to the sentiment-specific confidence range
	confidence := minConf + (normalized * (maxConf - minConf))
	return float32(confidence)
}
