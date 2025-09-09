package repository

import (
	"context"
	"strconv"
	"strings"
	"time"

	"github.com/cagdasdemirer/lounge/internal/db"
	"github.com/cagdasdemirer/lounge/internal/models"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"go.uber.org/zap"
)

type ProcessedCommentDB struct {
	collection *mongo.Collection
	logger     *zap.Logger
}

func NewProcessedCommentDB(mongoDB *db.MongoDB, logger *zap.Logger) *ProcessedCommentDB {
	return &ProcessedCommentDB{
		collection: mongoDB.GetCollection("processed_comments"),
		logger:     logger,
	}
}

func (db *ProcessedCommentDB) Save(ctx context.Context, comment *models.ProcessedComment) error {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	// Set created_at timestamp when document is about to be saved
	comment.SetCreatedAt()

	doc := comment.ToBSON()

	_, err := db.collection.InsertOne(ctx, doc)
	if err != nil {
		db.logger.Error("Failed to save processed comment",
			zap.String("comment_id", comment.CommentID),
			zap.Error(err))
		return err
	}

	db.logger.Debug("Processed comment saved to MongoDB",
		zap.String("comment_id", comment.CommentID),
		zap.String("sentiment", comment.Sentiment.String()),
		zap.Float32("confidence", comment.Confidence))

	return nil
}

func (db *ProcessedCommentDB) SaveBatch(ctx context.Context, comments []*models.ProcessedComment) error {
	if len(comments) == 0 {
		return nil
	}

	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	// Set created_at timestamp for all comments when batch is about to be saved
	for _, comment := range comments {
		comment.SetCreatedAt()
	}

	docs := make([]interface{}, len(comments))
	for i, comment := range comments {
		docs[i] = comment.ToBSON()
	}

	_, err := db.collection.InsertMany(ctx, docs)
	if err != nil {
		db.logger.Error("Failed to save batch of processed comments",
			zap.Int("count", len(comments)),
			zap.Error(err))
		return err
	}

	db.logger.Info("Batch of processed comments saved to MongoDB",
		zap.Int("count", len(comments)))

	return nil
}

func (db *ProcessedCommentDB) GetByCommentID(ctx context.Context, commentID string) (*models.ProcessedComment, error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	var result bson.M
	err := db.collection.FindOne(ctx, bson.M{"comment_id": commentID}).Decode(&result)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, nil // Not found
		}
		db.logger.Error("Failed to get processed comment by ID",
			zap.String("comment_id", commentID),
			zap.Error(err))
		return nil, err
	}

	processedComment, err := models.FromBSON(result)
	if err != nil {
		db.logger.Error("Failed to deserialize processed comment",
			zap.String("comment_id", commentID),
			zap.Error(err))
		return nil, err
	}

	return processedComment, nil
}

func (db *ProcessedCommentDB) GetBySentiment(ctx context.Context, sentiment string, limit int64) ([]*models.ProcessedComment, error) {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	filter := bson.M{"sentiment": sentiment}

	opts := options.Find().SetLimit(limit).SetSort(bson.D{{Key: "created_at", Value: -1}})

	cursor, err := db.collection.Find(ctx, filter, opts)
	if err != nil {
		db.logger.Error("Failed to get processed comments by sentiment",
			zap.String("sentiment", sentiment),
			zap.Error(err))
		return nil, err
	}
	defer cursor.Close(ctx)

	var results []*models.ProcessedComment
	for cursor.Next(ctx) {
		var result bson.M
		if err := cursor.Decode(&result); err != nil {
			db.logger.Error("Failed to decode processed comment", zap.Error(err))
			continue
		}

		processedComment, err := models.FromBSON(result)
		if err != nil {
			db.logger.Error("Failed to deserialize processed comment", zap.Error(err))
			continue
		}

		results = append(results, processedComment)
	}

	if err := cursor.Err(); err != nil {
		db.logger.Error("Cursor error", zap.Error(err))
		return nil, err
	}

	db.logger.Debug("Retrieved processed comments by sentiment",
		zap.String("sentiment", sentiment),
		zap.Int("count", len(results)))

	return results, nil
}

// CommentFilters represents query filters for the REST API
type CommentFilters struct {
	CommentID  string
	Sentiment  string
	ChannelID  *int
	CategoryID *int
	Page       int
	PerPage    int
	SortBy     string
	SortOrder  string
}

// GetTotalCount returns the total number of comments matching the filters
func (db *ProcessedCommentDB) GetTotalCount(ctx context.Context, filters CommentFilters) (int64, error) {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	filter := db.buildFilter(filters)

	count, err := db.collection.CountDocuments(ctx, filter)
	if err != nil {
		db.logger.Error("Failed to count processed comments", zap.Error(err))
		return 0, err
	}

	return count, nil
}

// GetCommentsWithFilters retrieves comments with filtering and pagination
func (db *ProcessedCommentDB) GetCommentsWithFilters(ctx context.Context, filters CommentFilters) ([]*models.ProcessedComment, error) {
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()

	// Build filter
	filter := db.buildFilter(filters)

	// Build sort options
	sortOrder := 1 // ascending
	if filters.SortOrder == "desc" {
		sortOrder = -1
	}

	// Build find options
	opts := options.Find().
		SetSkip(int64((filters.Page - 1) * filters.PerPage)).
		SetLimit(int64(filters.PerPage)).
		SetSort(bson.D{{Key: filters.SortBy, Value: sortOrder}})

	// Execute query
	cursor, err := db.collection.Find(ctx, filter, opts)
	if err != nil {
		db.logger.Error("Failed to get processed comments with filters", zap.Error(err))
		return nil, err
	}
	defer cursor.Close(ctx)

	// Process results
	var results []*models.ProcessedComment
	for cursor.Next(ctx) {
		var result bson.M
		if err := cursor.Decode(&result); err != nil {
			db.logger.Error("Failed to decode processed comment", zap.Error(err))
			continue
		}

		processedComment, err := models.FromBSON(result)
		if err != nil {
			db.logger.Error("Failed to deserialize processed comment", zap.Error(err))
			continue
		}

		results = append(results, processedComment)
	}

	if err := cursor.Err(); err != nil {
		db.logger.Error("Cursor error", zap.Error(err))
		return nil, err
	}

	db.logger.Debug("Retrieved processed comments with filters",
		zap.Int("count", len(results)),
		zap.String("filters", db.formatFilters(filters)))

	return results, nil
}

// buildFilter constructs MongoDB filter from CommentFilters
func (db *ProcessedCommentDB) buildFilter(filters CommentFilters) bson.M {
	filter := bson.M{}

	if filters.CommentID != "" {
		filter["comment_id"] = filters.CommentID
	}

	if filters.Sentiment != "" {
		filter["sentiment"] = filters.Sentiment
	}

	if filters.ChannelID != nil {
		filter["channel_id"] = *filters.ChannelID
	}

	if filters.CategoryID != nil {
		filter["category_id"] = *filters.CategoryID
	}

	return filter
}

// formatFilters creates a string representation of filters for logging
func (db *ProcessedCommentDB) formatFilters(filters CommentFilters) string {
	var parts []string

	if filters.CommentID != "" {
		parts = append(parts, "comment_id="+filters.CommentID)
	}
	if filters.Sentiment != "" {
		parts = append(parts, "sentiment="+filters.Sentiment)
	}
	if filters.ChannelID != nil {
		parts = append(parts, "channel_id="+strconv.Itoa(*filters.ChannelID))
	}
	if filters.CategoryID != nil {
		parts = append(parts, "category_id="+strconv.Itoa(*filters.CategoryID))
	}

	return strings.Join(parts, ",")
}
