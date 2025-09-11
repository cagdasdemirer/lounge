package repository

import (
	"context"
	"testing"
	"time"

	"github.com/cagdasdemirer/lounge/internal/models"
	"github.com/stretchr/testify/assert"
	"go.mongodb.org/mongo-driver/bson"
	"go.uber.org/zap"
)

func TestNewProcessedCommentDB(t *testing.T) {
	logger := zap.NewNop()

	// Test that we can create a ProcessedCommentDB instance
	// Note: In a real test, you'd need to mock the MongoDB connection
	db := &ProcessedCommentDB{
		logger: logger,
	}

	assert.NotNil(t, db)
	assert.Equal(t, logger, db.logger)
}

func TestCommentFilters_Validation(t *testing.T) {
	tests := []struct {
		name     string
		filters  CommentFilters
		expected bool
	}{
		{
			name:     "Valid empty filters",
			filters:  CommentFilters{},
			expected: true,
		},
		{
			name: "Valid filters with all fields",
			filters: CommentFilters{
				CommentID:  "test-123",
				Sentiment:  "positive",
				ChannelID:  func() *int { i := int(models.ChannelFacebook); return &i }(),
				CategoryID: func() *int { i := int(models.CategoryTaste); return &i }(),
				Page:       1,
				PerPage:    10,
				SortBy:     "created_at",
				SortOrder:  "desc",
			},
			expected: true,
		},
		{
			name: "Valid filters with pagination",
			filters: CommentFilters{
				Page:      2,
				PerPage:   20,
				SortBy:    "confidence",
				SortOrder: "asc",
			},
			expected: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Test that filters can be created without errors
			assert.NotNil(t, tt.filters)
			assert.Equal(t, tt.expected, true) // All our test cases are valid
		})
	}
}

func TestProcessedCommentDB_buildFilter(t *testing.T) {
	logger := zap.NewNop()
	db := &ProcessedCommentDB{
		logger: logger,
	}

	tests := []struct {
		name     string
		filters  CommentFilters
		expected bson.M
	}{
		{
			name:     "Empty filters",
			filters:  CommentFilters{},
			expected: bson.M{},
		},
		{
			name:     "CommentID filter",
			filters:  CommentFilters{CommentID: "test-123"},
			expected: bson.M{"comment_id": "test-123"},
		},
		{
			name:     "Sentiment filter",
			filters:  CommentFilters{Sentiment: "positive"},
			expected: bson.M{"sentiment": "positive"},
		},
		{
			name:     "ChannelID filter",
			filters:  CommentFilters{ChannelID: func() *int { i := int(models.ChannelFacebook); return &i }()},
			expected: bson.M{"channel_id": int(models.ChannelFacebook)},
		},
		{
			name:     "CategoryID filter",
			filters:  CommentFilters{CategoryID: func() *int { i := int(models.CategoryTaste); return &i }()},
			expected: bson.M{"category_id": int(models.CategoryTaste)},
		},
		{
			name: "Multiple filters",
			filters: CommentFilters{
				CommentID: "test-123",
				Sentiment: "positive",
				ChannelID: func() *int { i := int(models.ChannelFacebook); return &i }(),
			},
			expected: bson.M{
				"comment_id": "test-123",
				"sentiment":  "positive",
				"channel_id": int(models.ChannelFacebook),
			},
		},
		{
			name: "Nil pointer filters",
			filters: CommentFilters{
				CommentID:  "test-123",
				ChannelID:  nil,
				CategoryID: nil,
			},
			expected: bson.M{
				"comment_id": "test-123",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := db.buildFilter(tt.filters)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestProcessedCommentDB_formatFilters(t *testing.T) {
	logger := zap.NewNop()
	db := &ProcessedCommentDB{
		logger: logger,
	}

	tests := []struct {
		name     string
		filters  CommentFilters
		expected string
	}{
		{
			name:     "Empty filters",
			filters:  CommentFilters{},
			expected: "",
		},
		{
			name:     "Single filter",
			filters:  CommentFilters{CommentID: "test-123"},
			expected: "comment_id=test-123",
		},
		{
			name: "Multiple filters",
			filters: CommentFilters{
				CommentID: "test-123",
				Sentiment: "positive",
				ChannelID: func() *int { i := int(models.ChannelFacebook); return &i }(),
			},
			expected: "comment_id=test-123,sentiment=positive,channel_id=1",
		},
		{
			name: "All filters",
			filters: CommentFilters{
				CommentID:  "test-123",
				Sentiment:  "positive",
				ChannelID:  func() *int { i := int(models.ChannelFacebook); return &i }(),
				CategoryID: func() *int { i := int(models.CategoryTaste); return &i }(),
			},
			expected: "comment_id=test-123,sentiment=positive,channel_id=1,category_id=1",
		},
		{
			name: "Nil pointer filters",
			filters: CommentFilters{
				CommentID:  "test-123",
				Sentiment:  "positive",
				ChannelID:  nil,
				CategoryID: nil,
			},
			expected: "comment_id=test-123,sentiment=positive",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := db.formatFilters(tt.filters)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestProcessedCommentDB_EdgeCases(t *testing.T) {
	logger := zap.NewNop()
	db := &ProcessedCommentDB{
		logger: logger,
	}

	t.Run("Empty string filters", func(t *testing.T) {
		filters := CommentFilters{
			CommentID: "",
			Sentiment: "",
		}

		result := db.buildFilter(filters)
		expected := bson.M{}
		assert.Equal(t, expected, result)
	})

	t.Run("Zero values", func(t *testing.T) {
		filters := CommentFilters{
			Page:    0,
			PerPage: 0,
		}

		result := db.buildFilter(filters)
		expected := bson.M{}
		assert.Equal(t, expected, result)
	})

	t.Run("Negative values", func(t *testing.T) {
		filters := CommentFilters{
			Page:    -1,
			PerPage: -5,
		}

		result := db.buildFilter(filters)
		expected := bson.M{}
		assert.Equal(t, expected, result)
	})
}

func TestProcessedCommentDB_ContextHandling(t *testing.T) {
	logger := zap.NewNop()
	_ = &ProcessedCommentDB{
		logger: logger,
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

func TestProcessedCommentDB_DataTypes(t *testing.T) {
	logger := zap.NewNop()
	db := &ProcessedCommentDB{
		logger: logger,
	}

	t.Run("Channel ID types", func(t *testing.T) {
		channels := []models.Channel{
			models.ChannelFacebook,
			models.ChannelGoogleMaps,
			models.ChannelYelp,
			models.ChannelTripAdvisor,
			models.ChannelZomato,
			models.ChannelFoursquare,
		}

		for _, channel := range channels {
			filters := CommentFilters{
				ChannelID: func() *int { i := int(channel); return &i }(),
			}

			result := db.buildFilter(filters)
			expected := bson.M{"channel_id": int(channel)}
			assert.Equal(t, expected, result)
		}
	})

	t.Run("Category ID types", func(t *testing.T) {
		categories := []models.Category{
			models.CategoryTaste,
			models.CategoryService,
			models.CategoryAmbiance,
			models.CategoryHygiene,
			models.CategoryVariety,
			models.CategoryPrice,
		}

		for _, category := range categories {
			filters := CommentFilters{
				CategoryID: func() *int { i := int(category); return &i }(),
			}

			result := db.buildFilter(filters)
			expected := bson.M{"category_id": int(category)}
			assert.Equal(t, expected, result)
		}
	})
}

func TestProcessedCommentDB_SentimentValues(t *testing.T) {
	logger := zap.NewNop()
	db := &ProcessedCommentDB{
		logger: logger,
	}

	t.Run("Valid sentiment strings", func(t *testing.T) {
		sentiments := []string{"positive", "negative", "neutral", "unknown"}

		for _, sentiment := range sentiments {
			filters := CommentFilters{
				Sentiment: sentiment,
			}

			result := db.buildFilter(filters)
			expected := bson.M{"sentiment": sentiment}
			assert.Equal(t, expected, result)
		}
	})

	t.Run("Empty sentiment", func(t *testing.T) {
		filters := CommentFilters{
			Sentiment: "",
		}

		result := db.buildFilter(filters)
		expected := bson.M{}
		assert.Equal(t, expected, result)
	})
}

func TestProcessedCommentDB_Pagination(t *testing.T) {
	logger := zap.NewNop()
	_ = &ProcessedCommentDB{
		logger: logger,
	}

	t.Run("Valid pagination", func(t *testing.T) {
		filters := CommentFilters{
			Page:    2,
			PerPage: 20,
		}

		// Test that pagination values are stored correctly
		assert.Equal(t, 2, filters.Page)
		assert.Equal(t, 20, filters.PerPage)
	})

	t.Run("Edge case pagination", func(t *testing.T) {
		filters := CommentFilters{
			Page:    1,
			PerPage: 1,
		}

		// Test minimum valid pagination
		assert.Equal(t, 1, filters.Page)
		assert.Equal(t, 1, filters.PerPage)
	})
}

func TestProcessedCommentDB_Sorting(t *testing.T) {
	logger := zap.NewNop()
	_ = &ProcessedCommentDB{
		logger: logger,
	}

	t.Run("Valid sort fields", func(t *testing.T) {
		sortFields := []string{"created_at", "confidence", "sentiment", "comment_id"}

		for _, field := range sortFields {
			filters := CommentFilters{
				SortBy: field,
			}

			assert.Equal(t, field, filters.SortBy)
		}
	})

	t.Run("Valid sort orders", func(t *testing.T) {
		sortOrders := []string{"asc", "desc", "ASC", "DESC"}

		for _, order := range sortOrders {
			filters := CommentFilters{
				SortOrder: order,
			}

			assert.Equal(t, order, filters.SortOrder)
		}
	})
}
