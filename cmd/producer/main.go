package main

import (
	"flag"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/cagdasdemirer/lounge/internal"
	"github.com/cagdasdemirer/lounge/internal/kafka"
	"github.com/cagdasdemirer/lounge/internal/metrics"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

func main() {
	// Load environment variables from .env file
	if err := internal.LoadEnv(); err != nil {
		fmt.Printf("Warning: Failed to load .env file: %v\n", err)
		// Continue execution - environment variables might be set elsewhere
	}

	config := zap.NewProductionConfig()
	config.EncoderConfig.TimeKey = "ts"
	config.EncoderConfig.EncodeTime = zapcore.ISO8601TimeEncoder

	logger, err := config.Build()
	if err != nil {
		fmt.Printf("Failed to create logger: %v\n", err)
		os.Exit(1)
	}
	defer logger.Sync()

	logger.Info("Producer started")

	// Initialize metrics
	metrics.InitMetrics()
	m := metrics.GetMetrics()

	// Start Prometheus metrics server
	metricsPort := flag.String("metrics-port", "8081", "Prometheus metrics server port")
	minWords := flag.Int("minWords", 2, "Minimum number of words in the comment")
	maxWords := flag.Int("maxWords", 20, "Maximum number of words in the comment")
	minMs := flag.Int("minMs", 100, "Minimum number of milliseconds between comments")
	maxMs := flag.Int("maxMs", 1000, "Maximum number of milliseconds between comments")
	stopAfter := flag.Int("stopAfter", 0, "Stop after N comments (0 = infinite)")
	// Get Kafka URI from environment or use default
	kafkaURI, err := internal.GetKafkaURI()
	if err != nil {
		fmt.Printf("Warning: Failed to get Kafka URI: %v\n", err)
		kafkaURI = "localhost:9092"
	}

	broker := flag.String("broker", kafkaURI, "Kafka broker address")
	topic := flag.String("topic", "raw-comments", "Kafka topic name")
	flag.Parse()

	// Ensure topic exists
	if err := kafka.EnsureTopic(*broker, *topic, 3, 1, 604800000, "gzip", logger); err != nil {
		logger.Error("Failed to ensure topic", zap.Error(err))
		os.Exit(1)
	}

	// Start Prometheus metrics server
	go func() {
		http.Handle("/metrics", promhttp.Handler())
		logger.Info("Starting Prometheus metrics server", zap.String("port", *metricsPort))
		if err := http.ListenAndServe(":"+*metricsPort, nil); err != nil {
			logger.Error("Failed to start metrics server", zap.Error(err))
		}
	}()

	// Setup graceful shutdown
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	done := make(chan bool)
	publishCount := int64(0)
	publishErrors := int64(0)
	commentCount := int64(0)
	go func() {

		for {
			select {
			case <-done:
				return
			default:
				c := CreateRandomComment(*minWords, *maxWords)

				logger.Info("Generated comment", zap.Any("comment", c))
				commentCount++

				// Increment metrics
				m.TotalGeneratedComments.Inc()

				// Publish to Kafka (non-blocking)
				go func() {
					errChan := kafka.PublishMessageAsync(*broker, *topic, c, logger)
					if err := <-errChan; err != nil {
						logger.Error("Failed to publish message", zap.Error(err))
						publishErrors++
						m.KafkaPublishErrorsTotal.Inc()
					} else {
						publishCount++
					}
				}()

				// Check if we should stop after N comments
				if *stopAfter > 0 && commentCount >= int64(*stopAfter) {
					logger.Info("Generated all comments, waiting for publishes to complete...",
						zap.Int64("generated", commentCount))

					// Wait for all publishes to complete
					for {
						time.Sleep(100 * time.Millisecond)
						if int64(commentCount) == publishCount+publishErrors {
							close(done)
							return
						}
					}
				}

				time.Sleep(RandomInterval(*minMs, *maxMs))
			}
		}
	}()

	// Wait for either shutdown signal or goroutine to finish
	select {
	case <-sigChan:
		logger.Info("Shutting down gracefully...")
		close(done)
		// Give some time for in-flight publishes to complete
		time.Sleep(2 * time.Second)
	case <-done:
		logger.Info("Producer finished naturally.")
	}

	// Final summary
	logger.Info("Producer stopped",
		zap.Int64("total_generated", commentCount),
		zap.Int64("total_published", publishCount),
		zap.Int64("total_errors", publishErrors))
}
