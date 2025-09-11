package models

import (
	"testing"
	"time"

	"github.com/cagdasdemirer/lounge/proto/sentiment"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewProcessedComment(t *testing.T) {
	comment := Comment{
		CommentID:  "test-comment-123",
		ChannelID:  ChannelFacebook,
		CategoryID: CategoryTaste,
		Text:       "This is a test comment",
		ReceivedAt: "2023-01-01T12:00:00.000+03:00",
	}

	processedComment := NewProcessedComment(comment, sentiment.Sentiment_SENTIMENT_POSITIVE, 0.85)

	assert.Equal(t, comment.CommentID, processedComment.CommentID)
	assert.Equal(t, comment.ChannelID, processedComment.ChannelID)
	assert.Equal(t, comment.CategoryID, processedComment.CategoryID)
	assert.Equal(t, comment.Text, processedComment.Text)
	assert.Equal(t, comment.ReceivedAt, processedComment.ReceivedAt)
	assert.Equal(t, sentiment.Sentiment_SENTIMENT_POSITIVE, processedComment.Sentiment)
	assert.Equal(t, float32(0.85), processedComment.Confidence)
	assert.NotEmpty(t, processedComment.ProcessedAt)
	assert.Empty(t, processedComment.CreatedAt) // Should be empty initially
}

func TestProcessedComment_SetCreatedAt(t *testing.T) {
	pc := &ProcessedComment{
		CommentID: "test-123",
	}

	// Mock time to ensure consistent testing
	originalTime := time.Now()
	pc.SetCreatedAt()

	// Verify that CreatedAt is set and follows the expected format
	assert.NotEmpty(t, pc.CreatedAt)

	// Parse the timestamp to verify it's valid
	parsedTime, err := time.Parse("2006-01-02T15:04:05.000-0700", pc.CreatedAt)
	require.NoError(t, err)

	// Should be within a reasonable time range
	timeDiff := parsedTime.Sub(originalTime)
	assert.True(t, timeDiff < time.Second, "CreatedAt should be set to current time")
}

func TestProcessedComment_ToBSON(t *testing.T) {
	pc := &ProcessedComment{
		CommentID:   "test-comment-123",
		ChannelID:   ChannelFacebook,
		CategoryID:  CategoryTaste,
		Text:        "This is a test comment",
		ReceivedAt:  "2023-01-01T12:00:00.000+03:00",
		Sentiment:   sentiment.Sentiment_SENTIMENT_POSITIVE,
		Confidence:  0.85,
		ProcessedAt: "2023-01-01T12:01:00.000+03:00",
		CreatedAt:   "2023-01-01T12:02:00.000+03:00",
	}

	bsonDoc := pc.ToBSON()

	// Test that all expected fields are present
	assert.Len(t, bsonDoc, 9)

	// Convert to map for easier testing
	bsonMap := make(map[string]interface{})
	for _, elem := range bsonDoc {
		bsonMap[elem.Key] = elem.Value
	}

	assert.Equal(t, "test-comment-123", bsonMap["comment_id"])
	assert.Equal(t, "This is a test comment", bsonMap["text"])
	assert.Equal(t, "positive", bsonMap["sentiment"])
	assert.InDelta(t, 0.85, bsonMap["confidence"], 0.0001)
	assert.Equal(t, int32(ChannelFacebook), bsonMap["channel_id"])
	assert.Equal(t, int32(CategoryTaste), bsonMap["category_id"])
	assert.Equal(t, "2023-01-01T12:00:00.000+03:00", bsonMap["received_at"])
	assert.Equal(t, "2023-01-01T12:01:00.000+03:00", bsonMap["processed_at"])
	assert.Equal(t, "2023-01-01T12:02:00.000+03:00", bsonMap["created_at"])
}

func TestFromBSON_ValidDocument(t *testing.T) {
	bsonMap := map[string]interface{}{
		"comment_id":   "test-comment-123",
		"channel_id":   int32(ChannelFacebook),
		"category_id":  int32(CategoryTaste),
		"text":         "This is a test comment",
		"received_at":  "2023-01-01T12:00:00.000+03:00",
		"sentiment":    "positive",
		"confidence":   float64(0.85),
		"processed_at": "2023-01-01T12:01:00.000+03:00",
		"created_at":   "2023-01-01T12:02:00.000+03:00",
	}

	pc, err := FromBSON(bsonMap)
	require.NoError(t, err)

	assert.Equal(t, "test-comment-123", pc.CommentID)
	assert.Equal(t, ChannelFacebook, pc.ChannelID)
	assert.Equal(t, CategoryTaste, pc.CategoryID)
	assert.Equal(t, "This is a test comment", pc.Text)
	assert.Equal(t, "2023-01-01T12:00:00.000+03:00", pc.ReceivedAt)
	assert.Equal(t, sentiment.Sentiment_SENTIMENT_POSITIVE, pc.Sentiment)
	assert.Equal(t, float32(0.85), pc.Confidence)
	assert.Equal(t, "2023-01-01T12:01:00.000+03:00", pc.ProcessedAt)
	assert.Equal(t, "2023-01-01T12:02:00.000+03:00", pc.CreatedAt)
}

func TestFromBSON_WithTimeObjects(t *testing.T) {
	now := time.Now()
	bsonMap := map[string]interface{}{
		"comment_id":   "test-comment-123",
		"channel_id":   int32(ChannelFacebook),
		"category_id":  int32(CategoryTaste),
		"text":         "This is a test comment",
		"received_at":  "2023-01-01T12:00:00.000+03:00",
		"sentiment":    "positive",
		"confidence":   float64(0.85),
		"processed_at": now, // time.Time object
		"created_at":   now, // time.Time object
	}

	pc, err := FromBSON(bsonMap)
	require.NoError(t, err)

	assert.Equal(t, "test-comment-123", pc.CommentID)
	assert.Equal(t, sentiment.Sentiment_SENTIMENT_POSITIVE, pc.Sentiment)
	assert.Equal(t, float32(0.85), pc.Confidence)

	// Verify that time objects were converted to strings
	expectedProcessedAt := formatTimestampUTC3(now)
	expectedCreatedAt := formatTimestampUTC3(now)
	assert.Equal(t, expectedProcessedAt, pc.ProcessedAt)
	assert.Equal(t, expectedCreatedAt, pc.CreatedAt)
}

func TestFromBSON_WithEmptyCreatedAt(t *testing.T) {
	bsonMap := map[string]interface{}{
		"comment_id":   "test-comment-123",
		"channel_id":   int32(ChannelFacebook),
		"category_id":  int32(CategoryTaste),
		"text":         "This is a test comment",
		"received_at":  "2023-01-01T12:00:00.000+03:00",
		"sentiment":    "positive",
		"confidence":   float64(0.85),
		"processed_at": "2023-01-01T12:01:00.000+03:00",
		"created_at":   nil, // nil value
	}

	pc, err := FromBSON(bsonMap)
	require.NoError(t, err)

	assert.Equal(t, "test-comment-123", pc.CommentID)
	assert.Equal(t, sentiment.Sentiment_SENTIMENT_POSITIVE, pc.Sentiment)
	assert.Equal(t, "", pc.CreatedAt) // Should be empty string
}

func TestFromBSON_InvalidFields(t *testing.T) {
	tests := []struct {
		name     string
		bsonMap  map[string]interface{}
		expected string
	}{
		{
			name: "Missing comment_id",
			bsonMap: map[string]interface{}{
				"channel_id":  int32(ChannelFacebook),
				"category_id": int32(CategoryTaste),
				"text":        "This is a test comment",
				"received_at": "2023-01-01T12:00:00.000+03:00",
				"sentiment":   "positive",
				"confidence":  float64(0.85),
			},
			expected: "comment_id not found or invalid type",
		},
		{
			name: "Invalid comment_id type",
			bsonMap: map[string]interface{}{
				"comment_id":  123, // Should be string
				"channel_id":  int32(ChannelFacebook),
				"category_id": int32(CategoryTaste),
				"text":        "This is a test comment",
				"received_at": "2023-01-01T12:00:00.000+03:00",
				"sentiment":   "positive",
				"confidence":  float64(0.85),
			},
			expected: "comment_id not found or invalid type",
		},
		{
			name: "Invalid channel_id type",
			bsonMap: map[string]interface{}{
				"comment_id":  "test-comment-123",
				"channel_id":  "facebook", // Should be int32
				"category_id": int32(CategoryTaste),
				"text":        "This is a test comment",
				"received_at": "2023-01-01T12:00:00.000+03:00",
				"sentiment":   "positive",
				"confidence":  float64(0.85),
			},
			expected: "channel_id not found or invalid type",
		},
		{
			name: "Invalid sentiment type",
			bsonMap: map[string]interface{}{
				"comment_id":  "test-comment-123",
				"channel_id":  int32(ChannelFacebook),
				"category_id": int32(CategoryTaste),
				"text":        "This is a test comment",
				"received_at": "2023-01-01T12:00:00.000+03:00",
				"sentiment":   123, // Should be string
				"confidence":  float64(0.85),
			},
			expected: "sentiment not found or invalid type",
		},
		{
			name: "Invalid confidence type",
			bsonMap: map[string]interface{}{
				"comment_id":  "test-comment-123",
				"channel_id":  int32(ChannelFacebook),
				"category_id": int32(CategoryTaste),
				"text":        "This is a test comment",
				"received_at": "2023-01-01T12:00:00.000+03:00",
				"sentiment":   "positive",
				"confidence":  "0.85", // Should be float64
			},
			expected: "confidence not found or invalid type",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := FromBSON(tt.bsonMap)
			require.Error(t, err)
			assert.Contains(t, err.Error(), tt.expected)
		})
	}
}

func TestMapSentimentToString(t *testing.T) {
	tests := []struct {
		name      string
		sentiment sentiment.Sentiment
		expected  string
	}{
		{
			name:      "Positive sentiment",
			sentiment: sentiment.Sentiment_SENTIMENT_POSITIVE,
			expected:  "positive",
		},
		{
			name:      "Negative sentiment",
			sentiment: sentiment.Sentiment_SENTIMENT_NEGATIVE,
			expected:  "negative",
		},
		{
			name:      "Neutral sentiment",
			sentiment: sentiment.Sentiment_SENTIMENT_NEUTRAL,
			expected:  "neutral",
		},
		{
			name:      "Unknown sentiment",
			sentiment: sentiment.Sentiment_SENTIMENT_UNKNOWN,
			expected:  "unknown",
		},
		{
			name:      "Invalid sentiment",
			sentiment: sentiment.Sentiment(999),
			expected:  "unknown",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := mapSentimentToString(tt.sentiment)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestMapStringToSentiment(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected sentiment.Sentiment
	}{
		{
			name:     "Positive string",
			input:    "positive",
			expected: sentiment.Sentiment_SENTIMENT_POSITIVE,
		},
		{
			name:     "Negative string",
			input:    "negative",
			expected: sentiment.Sentiment_SENTIMENT_NEGATIVE,
		},
		{
			name:     "Neutral string",
			input:    "neutral",
			expected: sentiment.Sentiment_SENTIMENT_NEUTRAL,
		},
		{
			name:     "Unknown string",
			input:    "unknown",
			expected: sentiment.Sentiment_SENTIMENT_UNKNOWN,
		},
		{
			name:     "Invalid string",
			input:    "invalid",
			expected: sentiment.Sentiment_SENTIMENT_UNKNOWN,
		},
		{
			name:     "Empty string",
			input:    "",
			expected: sentiment.Sentiment_SENTIMENT_UNKNOWN,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := mapStringToSentiment(tt.input)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestFormatTimestampUTC3(t *testing.T) {
	// Test with a specific time
	testTime := time.Date(2023, 1, 1, 12, 0, 0, 0, time.UTC)
	result := formatTimestampUTC3(testTime)

	// Should be in UTC+3 format
	expected := "2023-01-01T15:00:00.000+0300" // 12:00 UTC + 3 hours
	assert.Equal(t, expected, result)
}

func TestProcessedComment_AllSentiments(t *testing.T) {
	comment := Comment{
		CommentID:  "test-comment-123",
		ChannelID:  ChannelFacebook,
		CategoryID: CategoryTaste,
		Text:       "This is a test comment",
		ReceivedAt: "2023-01-01T12:00:00.000+03:00",
	}

	sentiments := []sentiment.Sentiment{
		sentiment.Sentiment_SENTIMENT_POSITIVE,
		sentiment.Sentiment_SENTIMENT_NEGATIVE,
		sentiment.Sentiment_SENTIMENT_NEUTRAL,
		sentiment.Sentiment_SENTIMENT_UNKNOWN,
	}

	for _, sent := range sentiments {
		t.Run(sent.String(), func(t *testing.T) {
			pc := NewProcessedComment(comment, sent, 0.75)

			// Test BSON conversion
			bsonDoc := pc.ToBSON()

			// Convert to map for round-trip testing
			bsonMap := make(map[string]interface{})
			for _, elem := range bsonDoc {
				bsonMap[elem.Key] = elem.Value
			}

			// Test round-trip conversion
			convertedPC, err := FromBSON(bsonMap)
			require.NoError(t, err)

			assert.Equal(t, pc.CommentID, convertedPC.CommentID)
			assert.Equal(t, pc.Sentiment, convertedPC.Sentiment)
			assert.Equal(t, pc.Confidence, convertedPC.Confidence)
		})
	}
}
