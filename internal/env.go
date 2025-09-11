package internal

import (
	"fmt"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

type EnvKey string

const (
	Env           EnvKey = "ENV"
	MongoUser     EnvKey = "MONGO_USER"
	MongoPassword EnvKey = "MONGO_PASSWORD"
	MongoHost     EnvKey = "MONGO_HOST"
	MongoPort     EnvKey = "MONGO_PORT"
	MongoURI      EnvKey = "MONGO_URI"
	RedisHost     EnvKey = "REDIS_HOST"
	RedisPort     EnvKey = "REDIS_PORT"
	RedisPassword EnvKey = "REDIS_PASSWORD"
	RedisDB       EnvKey = "REDIS_DB"
	RedisTTL      EnvKey = "REDIS_TTL_HOURS"
	KafkaURI      EnvKey = "KAFKA_URI"
	GRPCEndpoint  EnvKey = "GRPC_ENDPOINT"
	SentimentRate EnvKey = "SENTIMENT_RATE_LIMIT"
	RestRateLimit EnvKey = "REST_RATE_LIMIT"
)

func GetMongoURI() (string, error) {
	if uri := os.Getenv(string(MongoURI)); uri != "" {
		return uri, nil
	}

	user := os.Getenv(string(MongoUser))
	if user == "" {
		user = "admin" // Default MongoDB user
	}

	password := os.Getenv(string(MongoPassword))
	if password == "" {
		password = "password" // Default MongoDB password
	}

	host := os.Getenv(string(MongoHost))
	if host == "" {
		host = "localhost" // Default MongoDB host
	}

	port := os.Getenv(string(MongoPort))
	if port == "" {
		port = "27017" // Default MongoDB port
	}

	uri := fmt.Sprintf("mongodb://%s:%s@%s:%s", user, password, host, port)
	return uri, nil
}

// GetRedisConfig returns Redis configuration from environment variables
func GetRedisConfig() (host, port, password string, db int, ttlHours int, err error) {
	// Default values
	host = "localhost"
	port = "6379"
	password = ""
	db = 0
	ttlHours = 24

	// Override with environment variables if set
	if h := os.Getenv(string(RedisHost)); h != "" {
		host = h
	}
	if p := os.Getenv(string(RedisPort)); p != "" {
		port = p
	}
	if pass := os.Getenv(string(RedisPassword)); pass != "" {
		password = pass
	}
	if d := os.Getenv(string(RedisDB)); d != "" {
		if dbInt, parseErr := strconv.Atoi(d); parseErr == nil {
			db = dbInt
		}
	}
	if t := os.Getenv(string(RedisTTL)); t != "" {
		if ttlInt, parseErr := strconv.Atoi(t); parseErr == nil && ttlInt > 0 {
			ttlHours = ttlInt
		}
	}

	return host, port, password, db, ttlHours, nil
}

// GetKafkaURI returns Kafka URI from environment variables
func GetKafkaURI() (string, error) {
	if uri := os.Getenv(string(KafkaURI)); uri != "" {
		return uri, nil
	}

	// Default Kafka URI
	return "localhost:9092", nil
}

// GetGRPCEndpoint returns gRPC endpoint from environment variables
func GetGRPCEndpoint() (string, error) {
	if endpoint := os.Getenv(string(GRPCEndpoint)); endpoint != "" {
		return endpoint, nil
	}

	// Default gRPC endpoint
	return "localhost:50051", nil
}

// GetSentimentRateLimit returns sentiment analysis rate limit from environment variables
func GetSentimentRateLimit() (int64, error) {
	if rateStr := os.Getenv(string(SentimentRate)); rateStr != "" {
		rate, err := strconv.ParseInt(rateStr, 10, 64)
		if err != nil {
			return 0, fmt.Errorf("invalid SENTIMENT_RATE_LIMIT value: %w", err)
		}
		return rate, nil
	}

	// Default rate limit: 100 requests per second
	return 100, nil
}

// GetRestRateLimit returns REST API rate limit from environment variables
func GetRestRateLimit() (int64, error) {
	if rateStr := os.Getenv(string(RestRateLimit)); rateStr != "" {
		rate, err := strconv.ParseInt(rateStr, 10, 64)
		if err != nil {
			return 0, fmt.Errorf("invalid REST_RATE_LIMIT value: %w", err)
		}
		return rate, nil
	}

	// Default rate limit: 100 requests per minute
	return 100, nil
}

// LoadEnv loads environment variables from .env file (default: .env)
func LoadEnv() error {
	return LoadEnvFile(".env")
}

// LoadEnvFile loads environment variables from a .env file using godotenv
func LoadEnvFile(filename string) error {
	err := godotenv.Load(filename)
	if err != nil {
		return fmt.Errorf("failed to load .env file: %w", err)
	}
	return nil
}
