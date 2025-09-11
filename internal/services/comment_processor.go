package services

import (
	"context"
	"encoding/json"
	"fmt"
	"math/rand"
	"sync"
	"time"

	"github.com/cagdasdemirer/lounge/internal/db/repository"
	"github.com/cagdasdemirer/lounge/internal/kafka"
	"github.com/cagdasdemirer/lounge/internal/metrics"
	"github.com/cagdasdemirer/lounge/internal/models"
	"github.com/cagdasdemirer/lounge/proto/sentiment"
	"go.uber.org/zap"
	"google.golang.org/grpc"
)

// CircuitBreaker implements a simple circuit breaker pattern
type CircuitBreaker struct {
	failures    int
	lastFailure time.Time
	threshold   int
	timeout     time.Duration
	mutex       sync.RWMutex
}

// GetFailures returns the current failure count (for logging)
func (cb *CircuitBreaker) GetFailures() int {
	cb.mutex.RLock()
	defer cb.mutex.RUnlock()
	return cb.failures
}

func NewCircuitBreaker(threshold int, timeout time.Duration) *CircuitBreaker {
	return &CircuitBreaker{
		threshold: threshold,
		timeout:   timeout,
	}
}

func (cb *CircuitBreaker) IsOpen() bool {
	cb.mutex.RLock()
	defer cb.mutex.RUnlock()

	if cb.failures >= cb.threshold {
		// For zero or negative timeout, circuit should close immediately
		if cb.timeout <= 0 {
			return false
		}
		return time.Since(cb.lastFailure) < cb.timeout
	}
	return false
}

func (cb *CircuitBreaker) RecordSuccess() {
	cb.mutex.Lock()
	defer cb.mutex.Unlock()
	cb.failures = 0
}

func (cb *CircuitBreaker) RecordFailure() {
	cb.mutex.Lock()
	defer cb.mutex.Unlock()
	cb.failures++
	cb.lastFailure = time.Now()
}

type CommentProcessor struct {
	sentimentClient sentiment.SentimentServiceClient
	mongoDB         *repository.ProcessedCommentDB
	broker          string
	processedTopic  string
	deadLetterTopic string
	logger          *zap.Logger

	// Batch processing for MongoDB
	mongoBatch     []*models.ProcessedComment
	mongoBatchSize int
	mongoMutex     sync.Mutex
	mongoTicker    *time.Ticker
	mongoFlushTime time.Duration

	// Kafka batch configuration
	kafkaBatchSize    int
	kafkaBatchTimeout time.Duration

	// Circuit breaker for gRPC
	circuitBreaker *CircuitBreaker

	// Random drop for testing
	randomDropRate float64
}

func NewCommentProcessor(grpcConn *grpc.ClientConn, mongoDB *repository.ProcessedCommentDB, broker, processedTopic, deadLetterTopic string, logger *zap.Logger) *CommentProcessor {
	processor := &CommentProcessor{
		sentimentClient:   sentiment.NewSentimentServiceClient(grpcConn),
		mongoDB:           mongoDB,
		broker:            broker,
		processedTopic:    processedTopic,
		deadLetterTopic:   deadLetterTopic,
		logger:            logger,
		mongoBatchSize:    200,                                  // Batch size for MongoDB writes
		mongoFlushTime:    5 * time.Second,                      // MongoDB flush interval
		kafkaBatchSize:    100,                                  // Batch size for Kafka writes
		kafkaBatchTimeout: 100 * time.Millisecond,               // Kafka batch timeout
		circuitBreaker:    NewCircuitBreaker(5, 30*time.Second), // 5 failures, 30s timeout
		randomDropRate:    0.005,                                // 0.5% random drop rate
	}

	// Start batch processing ticker
	processor.mongoTicker = time.NewTicker(processor.mongoFlushTime)
	go processor.batchProcessor()

	return processor
}

// ProcessMessage processes a single Kafka message asynchronously
func (p *CommentProcessor) ProcessMessage(ctx context.Context, messageData []byte) error {
	// Start timing
	start := time.Now()
	defer func() {
		metrics.GetMetrics().CommentProcessingDuration.Observe(time.Since(start).Seconds())
	}()

	// Increment received comments counter
	metrics.GetMetrics().TotalReceivedComments.Inc()

	// Random drop for testing failure scenarios (0.5% chance)
	if rand.Float64() < p.randomDropRate {
		p.logger.Warn("Randomly dropping message for testing",
			zap.Float64("drop_rate", p.randomDropRate),
			zap.ByteString("message_data", messageData))

		errorData := map[string]interface{}{
			"error_type": "random_drop",
			"message":    "Message randomly dropped for testing failure scenarios",
			"timestamp":  time.Now().UTC(),
		}
		metrics.GetMetrics().TotalDeadLetterQueue.Inc()
		return kafka.PublishToDeadLetter(ctx, p.broker, p.deadLetterTopic, errorData, messageData, p.logger)
	}

	// Parse the raw comment
	var comment models.Comment
	if err := json.Unmarshal(messageData, &comment); err != nil {
		p.logger.Error("Failed to parse comment", zap.Error(err), zap.ByteString("data", messageData))

		// Send to dead letter queue
		errorData := map[string]interface{}{
			"error_type": "parse_error",
			"message":    fmt.Sprintf("Failed to parse comment: %v", err),
			"timestamp":  time.Now().UTC(),
		}
		metrics.GetMetrics().TotalDeadLetterQueue.Inc()
		metrics.GetMetrics().ProcessingErrorsTotal.Inc()
		return kafka.PublishToDeadLetter(ctx, p.broker, p.deadLetterTopic, errorData, messageData, p.logger)
	}

	p.logger.Debug("Processing comment",
		zap.String("comment_id", comment.CommentID),
		zap.String("text", comment.Text))

	// Check circuit breaker before gRPC call
	if p.circuitBreaker.IsOpen() {
		p.logger.Warn("Circuit breaker is open, processing message with unknown sentiment",
			zap.String("comment_id", comment.CommentID),
			zap.Int("failures", p.circuitBreaker.GetFailures()))

		// Process message with unknown sentiment when circuit breaker is open
		processedComment := models.NewProcessedComment(comment, sentiment.Sentiment_SENTIMENT_UNKNOWN, 0.0)
		metrics.GetMetrics().TotalProcessedComments.Inc()
		metrics.GetMetrics().TotalUnknownComments.Inc()
		return p.publishProcessedComment(ctx, processedComment)
	}

	// Analyze sentiment with retry logic
	sentimentResp, err := p.analyzeSentimentWithRetry(ctx, comment.Text, 3)
	if err != nil {
		p.logger.Error("Sentiment analysis failed after retries",
			zap.String("comment_id", comment.CommentID),
			zap.Error(err))

		// Create processed comment with unknown sentiment
		processedComment := models.NewProcessedComment(comment, sentiment.Sentiment_SENTIMENT_UNKNOWN, 0.0)
		metrics.GetMetrics().TotalProcessedComments.Inc()
		metrics.GetMetrics().TotalUnknownComments.Inc()
		metrics.GetMetrics().GRPCErrorsTotal.Inc()

		// Still process the comment even if sentiment analysis fails
		return p.publishProcessedComment(ctx, processedComment)
	}

	// Record success in circuit breaker
	p.circuitBreaker.RecordSuccess()

	// Create processed comment with sentiment analysis result
	processedComment := models.NewProcessedComment(comment, sentimentResp.Sentiment, sentimentResp.Confidence)
	metrics.GetMetrics().TotalProcessedComments.Inc()

	// Increment sentiment-specific counters
	switch sentimentResp.Sentiment {
	case sentiment.Sentiment_SENTIMENT_POSITIVE:
		metrics.GetMetrics().TotalPositiveComments.Inc()
	case sentiment.Sentiment_SENTIMENT_NEGATIVE:
		metrics.GetMetrics().TotalNegativeComments.Inc()
	case sentiment.Sentiment_SENTIMENT_NEUTRAL:
		metrics.GetMetrics().TotalNeutralComments.Inc()
	case sentiment.Sentiment_SENTIMENT_UNKNOWN:
		metrics.GetMetrics().TotalUnknownComments.Inc()
	}

	p.logger.Info("Comment processed successfully",
		zap.String("comment_id", comment.CommentID),
		zap.String("sentiment", sentimentResp.Sentiment.String()),
		zap.Float32("confidence", sentimentResp.Confidence))

	// Publish to processed-comments topic and save to MongoDB
	return p.publishProcessedComment(ctx, processedComment)
}

// analyzeSentimentWithRetry analyzes sentiment with retry logic
func (p *CommentProcessor) analyzeSentimentWithRetry(ctx context.Context, text string, maxRetries int) (*sentiment.AnalyzeResponse, error) {
	var lastErr error
	start := time.Now()
	defer func() {
		metrics.GetMetrics().SentimentAnalysisDuration.Observe(time.Since(start).Seconds())
	}()

	for attempt := 0; attempt < maxRetries; attempt++ {
		// Check circuit breaker before each attempt
		if p.circuitBreaker.IsOpen() {
			p.logger.Debug("Circuit breaker is open, skipping sentiment analysis",
				zap.String("text", text),
				zap.Int("attempt", attempt+1),
				zap.Int("failures", p.circuitBreaker.GetFailures()))
			return nil, fmt.Errorf("circuit breaker open: gRPC service unavailable")
		}

		// Create context with timeout
		ctx, cancel := context.WithTimeout(ctx, 5*time.Second)

		// Prepare request
		req := &sentiment.AnalyzeRequest{
			Text: text,
		}

		// Call gRPC service
		resp, err := p.sentimentClient.AnalyzeSentiment(ctx, req)
		cancel()

		if err == nil {
			p.logger.Debug("Sentiment analysis successful",
				zap.String("text", text),
				zap.String("sentiment", resp.Sentiment.String()),
				zap.Float32("confidence", resp.Confidence),
				zap.Int("attempt", attempt+1))
			return resp, nil
		}

		lastErr = err
		p.logger.Warn("Sentiment analysis failed, retrying",
			zap.String("text", text),
			zap.Error(err),
			zap.Int("attempt", attempt+1))

		// Record failure in circuit breaker
		p.circuitBreaker.RecordFailure()

		// Check if circuit breaker opened after this failure
		if p.circuitBreaker.IsOpen() {
			p.logger.Info("Circuit breaker opened after failure, stopping retries",
				zap.String("text", text),
				zap.Int("attempt", attempt+1),
				zap.Int("failures", p.circuitBreaker.GetFailures()))
			return nil, fmt.Errorf("circuit breaker opened: gRPC service unavailable")
		}

		// Exponential backoff: 1s, 2s, 4s
		if attempt < maxRetries-1 {
			backoff := time.Duration(1<<attempt) * time.Second
			time.Sleep(backoff)
		}
	}

	p.logger.Error("Sentiment analysis failed after all retries",
		zap.String("text", text),
		zap.Error(lastErr))

	return nil, lastErr
}

// publishProcessedComment publishes the processed comment to Kafka and saves to MongoDB
func (p *CommentProcessor) publishProcessedComment(ctx context.Context, comment *models.ProcessedComment) error {
	// Add to MongoDB batch (async, non-blocking)
	p.addToMongoBatch(comment)

	// Publish to Kafka (sync for reliability)
	if err := p.publishToKafka(ctx, comment); err != nil {
		p.logger.Error("Failed to publish processed comment to Kafka",
			zap.String("comment_id", comment.CommentID),
			zap.Error(err))

		// Send to dead letter queue
		errorData := map[string]interface{}{
			"error_type": "kafka_error",
			"message":    fmt.Sprintf("Failed to publish to Kafka: %v", err),
			"timestamp":  time.Now().UTC(),
		}
		commentJSON, _ := json.Marshal(comment)
		metrics.GetMetrics().TotalDeadLetterQueue.Inc()
		metrics.GetMetrics().KafkaPublishErrorsTotal.Inc()
		return kafka.PublishToDeadLetter(ctx, p.broker, p.deadLetterTopic, errorData, commentJSON, p.logger)
	}

	p.logger.Info("Processed comment published successfully",
		zap.String("comment_id", comment.CommentID),
		zap.String("sentiment", comment.Sentiment.String()),
		zap.Float32("confidence", comment.Confidence))

	return nil
}

// addToMongoBatch adds a comment to the MongoDB batch
func (p *CommentProcessor) addToMongoBatch(comment *models.ProcessedComment) {
	p.mongoMutex.Lock()
	defer p.mongoMutex.Unlock()

	p.mongoBatch = append(p.mongoBatch, comment)

	// Flush batch if it's full
	if len(p.mongoBatch) >= p.mongoBatchSize {
		go p.flushMongoBatch()
	}
}

// flushMongoBatch flushes the MongoDB batch
func (p *CommentProcessor) flushMongoBatch() {
	p.mongoMutex.Lock()
	if len(p.mongoBatch) == 0 {
		p.mongoMutex.Unlock()
		return
	}

	// Copy batch and clear it
	batch := make([]*models.ProcessedComment, len(p.mongoBatch))
	copy(batch, p.mongoBatch)
	p.mongoBatch = p.mongoBatch[:0] // Clear slice but keep capacity
	p.mongoMutex.Unlock()

	// Save batch to MongoDB
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	start := time.Now()
	if err := p.mongoDB.SaveBatch(ctx, batch); err != nil {
		p.logger.Error("Failed to save batch to MongoDB",
			zap.Int("batch_size", len(batch)),
			zap.Error(err))
		metrics.GetMetrics().MongoDBWriteErrorsTotal.Inc()
	} else {
		p.logger.Debug("Successfully saved batch to MongoDB",
			zap.Int("batch_size", len(batch)))
		// Increment DB written comments counter
		metrics.GetMetrics().TotalDBWrittenComments.Add(float64(len(batch)))
	}
	metrics.GetMetrics().MongoDBWriteDuration.Observe(time.Since(start).Seconds())
}

// batchProcessor runs the periodic batch processor
func (p *CommentProcessor) batchProcessor() {
	for range p.mongoTicker.C {
		p.flushMongoBatch()
	}
}

// publishToKafka publishes a comment to Kafka with configurable batch settings
func (p *CommentProcessor) publishToKafka(ctx context.Context, comment *models.ProcessedComment) error {
	config := kafka.PublishConfig{
		Async:        true,
		BatchSize:    p.kafkaBatchSize,
		BatchTimeout: p.kafkaBatchTimeout,
	}
	return kafka.PublishMessage(ctx, p.broker, p.processedTopic, comment, config, p.logger)
}

// IsCircuitBreakerOpen returns whether the circuit breaker is currently open
func (p *CommentProcessor) IsCircuitBreakerOpen() bool {
	return p.circuitBreaker.IsOpen()
}

// Close cleans up resources
func (p *CommentProcessor) Close() {
	p.mongoTicker.Stop()
	// Flush any remaining batch
	p.flushMongoBatch()
}
