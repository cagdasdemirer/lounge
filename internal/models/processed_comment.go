package models

import (
	"fmt"
	"time"

	"github.com/cagdasdemirer/lounge/proto/sentiment"
	"go.mongodb.org/mongo-driver/bson"
)

// formatTimestampUTC3 formats time to UTC+3 with milliseconds
func formatTimestampUTC3(t time.Time) string {
	utc3 := time.FixedZone("UTC+3", 3*60*60)
	return t.In(utc3).Format("2006-01-02T15:04:05.000-0700")
}

// SetCreatedAt sets the created_at timestamp when document is saved to MongoDB
func (pc *ProcessedComment) SetCreatedAt() {
	pc.CreatedAt = formatTimestampUTC3(time.Now().UTC())
}

type ProcessedComment struct {
	CommentID   string              `bson:"comment_id" json:"comment_id"`
	ChannelID   Channel             `bson:"channel_id" json:"channel_id"`
	CategoryID  Category            `bson:"category_id" json:"category_id"`
	Text        string              `bson:"text" json:"text"`
	ReceivedAt  string              `bson:"received_at" json:"received_at"`
	Sentiment   sentiment.Sentiment `bson:"sentiment" json:"sentiment"`
	Confidence  float32             `bson:"confidence" json:"confidence"`
	ProcessedAt string              `bson:"processed_at" json:"processed_at"`
	CreatedAt   string              `bson:"created_at" json:"created_at"`
}

func NewProcessedComment(comment Comment, sentiment sentiment.Sentiment, confidence float32) *ProcessedComment {
	now := time.Now().UTC()
	return &ProcessedComment{
		CommentID:   comment.CommentID,
		ChannelID:   comment.ChannelID,
		CategoryID:  comment.CategoryID,
		Text:        comment.Text,
		ReceivedAt:  comment.ReceivedAt, // Use the original received_at from comment
		Sentiment:   sentiment,
		Confidence:  confidence,
		ProcessedAt: formatTimestampUTC3(now), // Set when gRPC response is received
		CreatedAt:   "",                       // Will be set when document is created in MongoDB
	}
}

// ToBSON converts ProcessedComment to BSON document for MongoDB
func (pc *ProcessedComment) ToBSON() bson.D {
	return bson.D{
		{Key: "comment_id", Value: pc.CommentID},                      // 2
		{Key: "text", Value: pc.Text},                                 // 3
		{Key: "sentiment", Value: mapSentimentToString(pc.Sentiment)}, // 4
		{Key: "confidence", Value: float64(pc.Confidence)},            // 5
		{Key: "channel_id", Value: int32(pc.ChannelID)},               // 6
		{Key: "category_id", Value: int32(pc.CategoryID)},             // 7
		{Key: "received_at", Value: pc.ReceivedAt},                    // 8
		{Key: "processed_at", Value: pc.ProcessedAt},                  // 9
		{Key: "created_at", Value: pc.CreatedAt},                      // 10
	}
}

// FromBSON creates a ProcessedComment from BSON document
func FromBSON(result map[string]interface{}) (*ProcessedComment, error) {
	// Safely extract all fields from flattened structure
	commentID, ok := result["comment_id"].(string)
	if !ok {
		return nil, fmt.Errorf("comment_id not found or invalid type")
	}

	channelIDVal, ok := result["channel_id"].(int32)
	if !ok {
		return nil, fmt.Errorf("channel_id not found or invalid type")
	}

	categoryIDVal, ok := result["category_id"].(int32)
	if !ok {
		return nil, fmt.Errorf("category_id not found or invalid type")
	}

	text, ok := result["text"].(string)
	if !ok {
		return nil, fmt.Errorf("text not found or invalid type")
	}

	receivedAt, ok := result["received_at"].(string)
	if !ok {
		return nil, fmt.Errorf("received_at not found or invalid type")
	}

	// Parse sentiment from string (supports both old and new formats)
	sentimentStr, ok := result["sentiment"].(string)
	if !ok {
		return nil, fmt.Errorf("sentiment not found or invalid type")
	}
	sentimentValue := mapStringToSentiment(sentimentStr)

	confidenceVal, ok := result["confidence"].(float64)
	if !ok {
		return nil, fmt.Errorf("confidence not found or invalid type")
	}

	// Handle processed_at - can be time.Time (old format) or string (new format)
	var processedAtStr string
	if processedAtTime, ok := result["processed_at"].(time.Time); ok {
		processedAtStr = formatTimestampUTC3(processedAtTime)
	} else if processedAtStrVal, ok := result["processed_at"].(string); ok {
		processedAtStr = processedAtStrVal
	} else {
		return nil, fmt.Errorf("processed_at not found or invalid type")
	}

	// Handle created_at - can be time.Time (old format), string (new format), or empty
	var createdAtStr string
	if createdAtTime, ok := result["created_at"].(time.Time); ok {
		createdAtStr = formatTimestampUTC3(createdAtTime)
	} else if createdAtStrVal, ok := result["created_at"].(string); ok {
		createdAtStr = createdAtStrVal
	} else if result["created_at"] == nil || result["created_at"] == "" {
		// Handle empty created_at (for backward compatibility)
		createdAtStr = ""
	} else {
		return nil, fmt.Errorf("created_at not found or invalid type")
	}

	return &ProcessedComment{
		CommentID:   commentID,
		ChannelID:   Channel(channelIDVal),
		CategoryID:  Category(categoryIDVal),
		Text:        text,
		ReceivedAt:  receivedAt,
		Sentiment:   sentimentValue,
		Confidence:  float32(confidenceVal),
		ProcessedAt: processedAtStr,
		CreatedAt:   createdAtStr,
	}, nil
}

// mapSentimentToString converts protobuf sentiment enum to simple string
func mapSentimentToString(sentiment sentiment.Sentiment) string {
	switch sentiment {
	case 1: // SENTIMENT_POSITIVE
		return "positive"
	case 2: // SENTIMENT_NEGATIVE
		return "negative"
	case 3: // SENTIMENT_NEUTRAL
		return "neutral"
	case 0: // SENTIMENT_UNKNOWN
		return "unknown"
	default:
		return "unknown"
	}
}

// mapStringToSentiment converts string back to protobuf sentiment enum
func mapStringToSentiment(sentimentStr string) sentiment.Sentiment {
	switch sentimentStr {
	// New format (simple strings)
	case "positive":
		return 1 // SENTIMENT_POSITIVE
	case "negative":
		return 2 // SENTIMENT_NEGATIVE
	case "neutral":
		return 3 // SENTIMENT_NEUTRAL
	case "unknown":
		return 0 // SENTIMENT_UNKNOWN
	default:
		return 0
	}
}
