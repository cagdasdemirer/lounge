package main

import (
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/cagdasdemirer/lounge/internal/db/repository"
	"github.com/cagdasdemirer/lounge/internal/models"
	"github.com/cagdasdemirer/lounge/proto/sentiment"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// convertToAPIResponse converts ProcessedComment to CommentAPIResponse
func convertToAPIResponse(pc *models.ProcessedComment) *CommentAPIResponse {
	return &CommentAPIResponse{
		CommentID:   pc.CommentID,
		Text:        pc.Text,
		Sentiment:   mapSentimentToString(pc.Sentiment),
		Confidence:  pc.Confidence,
		ChannelID:   mapChannelToString(pc.ChannelID),
		CategoryID:  mapCategoryToString(pc.CategoryID),
		ReceivedAt:  pc.ReceivedAt,
		ProcessedAt: pc.ProcessedAt,
		CreatedAt:   pc.CreatedAt,
	}
}

// mapSentimentToString converts protobuf sentiment enum to string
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

// mapChannelToString converts channel enum to string
func mapChannelToString(channel models.Channel) string {
	switch channel {
	case 1:
		return "facebook"
	case 2:
		return "google_maps"
	case 3:
		return "yelp"
	case 4:
		return "trip_advisor"
	case 5:
		return "zomato"
	case 6:
		return "foursquare"
	default:
		return "unknown"
	}
}

// mapCategoryToString converts category enum to string
func mapCategoryToString(category models.Category) string {
	switch category {
	case 1:
		return "taste"
	case 2:
		return "service"
	case 3:
		return "ambiance"
	case 4:
		return "hygiene"
	case 5:
		return "variety"
	case 6:
		return "price"
	default:
		return "unknown"
	}
}

// mapStringToChannel converts string back to channel enum
func mapStringToChannel(channelStr string) int {
	switch channelStr {
	case "facebook":
		return 1
	case "google_maps":
		return 2
	case "yelp":
		return 3
	case "trip_advisor":
		return 4
	case "zomato":
		return 5
	case "foursquare":
		return 6
	default:
		return 0
	}
}

// mapStringToCategory converts string back to category enum
func mapStringToCategory(categoryStr string) int {
	switch categoryStr {
	case "taste":
		return 1
	case "service":
		return 2
	case "ambiance":
		return 3
	case "hygiene":
		return 4
	case "variety":
		return 5
	case "price":
		return 6
	default:
		return 0
	}
}

// CommentResponse represents the response structure for comments
type CommentResponse struct {
	Comments   []*models.ProcessedComment `json:"comments"`
	Pagination PaginationInfo             `json:"pagination"`
	TotalCount int64                      `json:"total_count"`
	QueryTime  int64                      `json:"query_time_ms"`
}

// PaginationInfo contains pagination metadata
type PaginationInfo struct {
	Page       int  `json:"page"`
	PerPage    int  `json:"per_page"`
	TotalPages int  `json:"total_pages"`
	HasNext    bool `json:"has_next"`
	HasPrev    bool `json:"has_prev"`
}

// SingleCommentResponse represents the response structure for a single comment
type SingleCommentResponse struct {
	Comment   *models.ProcessedComment `json:"comment"`
	QueryTime int64                    `json:"query_time_ms"`
}

// CommentAPIResponse represents a comment in API response format (matches MongoDB field order)
type CommentAPIResponse struct {
	CommentID   string  `json:"comment_id"`
	Text        string  `json:"text"`
	Sentiment   string  `json:"sentiment"`
	Confidence  float32 `json:"confidence"`
	ChannelID   string  `json:"channel_id"`
	CategoryID  string  `json:"category_id"`
	ReceivedAt  string  `json:"received_at"`
	ProcessedAt string  `json:"processed_at"`
	CreatedAt   string  `json:"created_at"`
}

// CommentListResponse represents the response structure for comments list
type CommentListResponse struct {
	Comments   []*CommentAPIResponse `json:"comments"`
	Pagination PaginationInfo        `json:"pagination"`
	TotalCount int64                 `json:"total_count"`
	QueryTime  int64                 `json:"query_time_ms"`
}

// SingleCommentAPIResponse represents the response structure for a single comment
type SingleCommentAPIResponse struct {
	Comment   *CommentAPIResponse `json:"comment"`
	QueryTime int64               `json:"query_time_ms"`
}

// getComments handles GET /api/v1/comments with filtering and pagination
// @Summary Get processed comments
// @Description Retrieve processed comments with filtering, pagination, and sorting options
// @Tags comments
// @Accept json
// @Produce json
// @Param sentiment query string false "Filter by sentiment" Enums(positive, negative, neutral, unknown)
// @Param channel query string false "Filter by channel" Enums(facebook, google_maps, yelp, trip_advisor, zomato, foursquare)
// @Param category query string false "Filter by category" Enums(taste, service, ambiance, hygiene, variety, price)
// @Param page query int false "Page number" default(1)
// @Param per_page query int false "Items per page (1-100)" default(20)
// @Param sort_by query string false "Sort field" Enums(created_at, processed_at, received_at, confidence, sentiment) default(created_at)
// @Param sort_order query string false "Sort order" Enums(asc, desc) default(desc)
// @Success 200 {object} CommentListResponse
// @Failure 400 {object} map[string]string
// @Failure 429 {object} map[string]interface{}
// @Failure 500 {object} map[string]string
// @Router /comments [get]
func getComments(repo *repository.ProcessedCommentDB, logger *zap.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		startTime := time.Now()

		// Parse query parameters
		filters := parseFilters(c)

		// Validate pagination
		if filters.Page < 1 {
			filters.Page = 1
		}
		if filters.PerPage < 1 || filters.PerPage > 100 {
			filters.PerPage = 20 // Default page size
		}

		// Get total count for pagination
		totalCount, err := repo.GetTotalCount(c.Request.Context(), filters)
		if err != nil {
			logger.Error("Failed to get total count", zap.Error(err))
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": "Failed to retrieve comments",
			})
			return
		}

		// Get comments with pagination
		comments, err := repo.GetCommentsWithFilters(c.Request.Context(), filters)
		if err != nil {
			logger.Error("Failed to get comments", zap.Error(err))
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": "Failed to retrieve comments",
			})
			return
		}

		// Calculate pagination info
		totalPages := int((totalCount + int64(filters.PerPage) - 1) / int64(filters.PerPage))
		pagination := PaginationInfo{
			Page:       filters.Page,
			PerPage:    filters.PerPage,
			TotalPages: totalPages,
			HasNext:    filters.Page < totalPages,
			HasPrev:    filters.Page > 1,
		}

		// Calculate query time
		queryTime := time.Since(startTime).Milliseconds()

		// Convert comments to API response format
		apiComments := make([]*CommentAPIResponse, len(comments))
		for i, comment := range comments {
			apiComments[i] = convertToAPIResponse(comment)
		}

		// Prepare response
		response := CommentListResponse{
			Comments:   apiComments,
			Pagination: pagination,
			TotalCount: totalCount,
			QueryTime:  queryTime,
		}

		// Disable caching for real-time data
		c.Header("Cache-Control", "no-cache, no-store, must-revalidate")
		c.Header("Pragma", "no-cache")
		c.Header("Expires", "0")
		c.Header("X-Total-Count", strconv.FormatInt(totalCount, 10))
		c.Header("X-Query-Time", strconv.FormatInt(queryTime, 10))

		logger.Info("Comments retrieved successfully",
			zap.Int("count", len(comments)),
			zap.Int64("total", totalCount),
			zap.Int64("query_time_ms", queryTime),
			zap.String("filters", formatFilters(filters)))

		c.JSON(http.StatusOK, response)
	}
}

// parseFilters extracts and validates query parameters
func parseFilters(c *gin.Context) repository.CommentFilters {
	filters := repository.CommentFilters{
		Page:      1,
		PerPage:   20,
		SortBy:    "created_at",
		SortOrder: "desc",
	}

	// Parse pagination
	if page := c.Query("page"); page != "" {
		if p, err := strconv.Atoi(page); err == nil && p > 0 {
			filters.Page = p
		}
	}

	if perPage := c.Query("per_page"); perPage != "" {
		if pp, err := strconv.Atoi(perPage); err == nil && pp > 0 && pp <= 100 {
			filters.PerPage = pp
		}
	}

	// Parse filters (comment_id is now only used in path parameter)

	if sentiment := c.Query("sentiment"); sentiment != "" {
		// Validate sentiment values
		validSentiments := map[string]bool{
			"positive": true,
			"negative": true,
			"neutral":  true,
			"unknown":  true,
		}
		if validSentiments[sentiment] {
			filters.Sentiment = sentiment
		}
	}

	if channel := c.Query("channel"); channel != "" {
		// Convert string channel to int
		if channelInt := mapStringToChannel(channel); channelInt != 0 {
			filters.ChannelID = &channelInt
		}
	}

	if category := c.Query("category"); category != "" {
		// Convert string category to int
		if categoryInt := mapStringToCategory(category); categoryInt != 0 {
			filters.CategoryID = &categoryInt
		}
	}

	// Parse sorting
	if sortBy := c.Query("sort_by"); sortBy != "" {
		validSortFields := map[string]bool{
			"created_at":   true,
			"processed_at": true,
			"received_at":  true,
			"confidence":   true,
			"sentiment":    true,
		}
		if validSortFields[sortBy] {
			filters.SortBy = sortBy
		}
	}

	if sortOrder := c.Query("sort_order"); sortOrder != "" {
		if sortOrder == "asc" || sortOrder == "desc" {
			filters.SortOrder = sortOrder
		}
	}

	return filters
}

// formatFilters creates a string representation of filters for logging
func formatFilters(filters repository.CommentFilters) string {
	var parts []string

	if filters.Sentiment != "" {
		parts = append(parts, "sentiment="+filters.Sentiment)
	}
	if filters.ChannelID != nil {
		channelStr := mapChannelToString(models.Channel(*filters.ChannelID))
		parts = append(parts, "channel="+channelStr)
	}
	if filters.CategoryID != nil {
		categoryStr := mapCategoryToString(models.Category(*filters.CategoryID))
		parts = append(parts, "category="+categoryStr)
	}

	parts = append(parts, "page="+strconv.Itoa(filters.Page))
	parts = append(parts, "per_page="+strconv.Itoa(filters.PerPage))
	parts = append(parts, "sort="+filters.SortBy+":"+filters.SortOrder)

	return strings.Join(parts, ",")
}

// getCommentByID handles GET /api/v1/comments/:comment_id - returns single comment by ID
// @Summary Get comment by ID
// @Description Retrieve a specific comment by its unique ID
// @Tags comments
// @Accept json
// @Produce json
// @Param comment_id path string true "Comment ID"
// @Success 200 {object} SingleCommentAPIResponse
// @Failure 400 {object} map[string]string
// @Failure 404 {object} map[string]string
// @Failure 429 {object} map[string]interface{}
// @Failure 500 {object} map[string]string
// @Router /comments/{comment_id} [get]
func getCommentByID(repo *repository.ProcessedCommentDB, logger *zap.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		startTime := time.Now()

		// Get comment_id from path parameter
		commentID := c.Param("comment_id")
		if commentID == "" {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": "comment_id is required in path",
			})
			return
		}

		// Get the specific comment by ID (no filters needed since ID is unique)
		comment, err := repo.GetByCommentID(c.Request.Context(), commentID)
		if err != nil {
			logger.Error("Failed to get comment by ID",
				zap.String("comment_id", commentID),
				zap.Error(err))
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": "Failed to retrieve comment",
			})
			return
		}

		// Check if comment exists
		if comment == nil {
			c.JSON(http.StatusNotFound, gin.H{
				"error":      "Comment not found",
				"comment_id": commentID,
			})
			return
		}

		// Calculate query time
		queryTime := time.Since(startTime).Milliseconds()

		// Convert comment to API response format
		apiComment := convertToAPIResponse(comment)

		// Prepare response
		response := SingleCommentAPIResponse{
			Comment:   apiComment,
			QueryTime: queryTime,
		}

		// Disable caching for real-time data
		c.Header("Cache-Control", "no-cache, no-store, must-revalidate")
		c.Header("Pragma", "no-cache")
		c.Header("Expires", "0")
		c.Header("X-Query-Time", strconv.FormatInt(queryTime, 10))

		logger.Info("Comment retrieved by ID successfully",
			zap.String("comment_id", commentID),
			zap.Int64("query_time_ms", queryTime))

		c.JSON(http.StatusOK, response)
	}
}
