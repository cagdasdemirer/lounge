package services

import (
	"context"
	"hash/fnv"
	"math"

	"github.com/cagdasdemirer/lounge/proto/sentiment"
	"go.uber.org/zap"
)

type SentimentService struct {
	sentiment.UnimplementedSentimentServiceServer
	logger *zap.Logger
	// Weights for sentiment distribution [unknown, positive, negative, neutral]
	weights [4]float32
}

func NewSentimentService(logger *zap.Logger) *SentimentService {
	return &SentimentService{
		logger: logger,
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
	text := req.GetText()

	// Hash the input text for deterministic results
	hash := s.hashText(text)

	// Map hash to sentiment using weighted distribution
	sentimentValue := s.getWeightedSentiment(hash)

	// Calculate confidence based on sentiment type and hash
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

	s.logger.Info("Analyzed sentiment",
		zap.String("text", text),
		zap.String("sentiment", sentimentType.String()),
		zap.Float32("confidence", confidence),
		zap.Uint32("hash", hash))

	return &sentiment.AnalyzeResponse{
		Sentiment:  sentimentType,
		Confidence: confidence,
	}, nil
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
