package internal

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestEnvKey_String(t *testing.T) {
	tests := []struct {
		name     string
		envKey   EnvKey
		expected string
	}{
		{
			name:     "Environment key",
			envKey:   Env,
			expected: "ENV",
		},
		{
			name:     "MongoDB URI key",
			envKey:   MongoURI,
			expected: "MONGO_URI",
		},
		{
			name:     "Redis host key",
			envKey:   RedisHost,
			expected: "REDIS_HOST",
		},
		{
			name:     "Kafka URI key",
			envKey:   KafkaURI,
			expected: "KAFKA_URI",
		},
		{
			name:     "gRPC endpoint key",
			envKey:   GRPCEndpoint,
			expected: "GRPC_ENDPOINT",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := string(tt.envKey)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestGetMongoURI_WithEnvironmentVariables(t *testing.T) {
	// Save original environment
	originalEnv := make(map[string]string)
	envVars := []string{"MONGO_URI", "MONGO_USER", "MONGO_PASSWORD", "MONGO_HOST", "MONGO_PORT"}
	for _, env := range envVars {
		originalEnv[env] = os.Getenv(env)
	}

	// Clean up after test
	defer func() {
		for env, value := range originalEnv {
			if value == "" {
				os.Unsetenv(env)
			} else {
				os.Setenv(env, value)
			}
		}
	}()

	t.Run("With MONGO_URI set", func(t *testing.T) {
		// Set MONGO_URI
		os.Setenv("MONGO_URI", "mongodb://custom:custom@custom:27017")
		os.Unsetenv("MONGO_USER")
		os.Unsetenv("MONGO_PASSWORD")
		os.Unsetenv("MONGO_HOST")
		os.Unsetenv("MONGO_PORT")

		uri, err := GetMongoURI()
		require.NoError(t, err)
		assert.Equal(t, "mongodb://custom:custom@custom:27017", uri)
	})

	t.Run("With individual components set", func(t *testing.T) {
		// Unset MONGO_URI and set individual components
		os.Unsetenv("MONGO_URI")
		os.Setenv("MONGO_USER", "testuser")
		os.Setenv("MONGO_PASSWORD", "testpass")
		os.Setenv("MONGO_HOST", "testhost")
		os.Setenv("MONGO_PORT", "27018")

		uri, err := GetMongoURI()
		require.NoError(t, err)
		assert.Equal(t, "mongodb://testuser:testpass@testhost:27018", uri)
	})

	t.Run("With partial components set", func(t *testing.T) {
		// Unset MONGO_URI and set only some components
		os.Unsetenv("MONGO_URI")
		os.Setenv("MONGO_USER", "testuser")
		os.Unsetenv("MONGO_PASSWORD")
		os.Setenv("MONGO_HOST", "testhost")
		os.Unsetenv("MONGO_PORT")

		uri, err := GetMongoURI()
		require.NoError(t, err)
		assert.Equal(t, "mongodb://testuser:password@testhost:27017", uri)
	})

	t.Run("With no environment variables (defaults)", func(t *testing.T) {
		// Unset all environment variables
		os.Unsetenv("MONGO_URI")
		os.Unsetenv("MONGO_USER")
		os.Unsetenv("MONGO_PASSWORD")
		os.Unsetenv("MONGO_HOST")
		os.Unsetenv("MONGO_PORT")

		uri, err := GetMongoURI()
		require.NoError(t, err)
		assert.Equal(t, "mongodb://admin:password@localhost:27017", uri)
	})
}

func TestGetRedisConfig_WithEnvironmentVariables(t *testing.T) {
	// Save original environment
	originalEnv := make(map[string]string)
	envVars := []string{"REDIS_HOST", "REDIS_PORT", "REDIS_PASSWORD", "REDIS_DB", "REDIS_TTL_HOURS"}
	for _, env := range envVars {
		originalEnv[env] = os.Getenv(env)
	}

	// Clean up after test
	defer func() {
		for env, value := range originalEnv {
			if value == "" {
				os.Unsetenv(env)
			} else {
				os.Setenv(env, value)
			}
		}
	}()

	t.Run("With all environment variables set", func(t *testing.T) {
		os.Setenv("REDIS_HOST", "redis.example.com")
		os.Setenv("REDIS_PORT", "6380")
		os.Setenv("REDIS_PASSWORD", "secret")
		os.Setenv("REDIS_DB", "5")
		os.Setenv("REDIS_TTL_HOURS", "48")

		host, port, password, db, ttlHours, err := GetRedisConfig()
		require.NoError(t, err)
		assert.Equal(t, "redis.example.com", host)
		assert.Equal(t, "6380", port)
		assert.Equal(t, "secret", password)
		assert.Equal(t, 5, db)
		assert.Equal(t, 48, ttlHours)
	})

	t.Run("With partial environment variables set", func(t *testing.T) {
		os.Setenv("REDIS_HOST", "custom.redis.com")
		os.Unsetenv("REDIS_PORT")
		os.Setenv("REDIS_PASSWORD", "mypass")
		os.Unsetenv("REDIS_DB")
		os.Setenv("REDIS_TTL_HOURS", "12")

		host, port, password, db, ttlHours, err := GetRedisConfig()
		require.NoError(t, err)
		assert.Equal(t, "custom.redis.com", host)
		assert.Equal(t, "6379", port) // default
		assert.Equal(t, "mypass", password)
		assert.Equal(t, 0, db) // default
		assert.Equal(t, 12, ttlHours)
	})

	t.Run("With no environment variables (defaults)", func(t *testing.T) {
		// Unset all environment variables
		for _, env := range envVars {
			os.Unsetenv(env)
		}

		host, port, password, db, ttlHours, err := GetRedisConfig()
		require.NoError(t, err)
		assert.Equal(t, "localhost", host)
		assert.Equal(t, "6379", port)
		assert.Equal(t, "", password)
		assert.Equal(t, 0, db)
		assert.Equal(t, 24, ttlHours)
	})

	t.Run("With invalid REDIS_DB value", func(t *testing.T) {
		os.Setenv("REDIS_DB", "invalid")
		os.Unsetenv("REDIS_HOST")
		os.Unsetenv("REDIS_PORT")
		os.Unsetenv("REDIS_PASSWORD")
		os.Unsetenv("REDIS_TTL_HOURS")

		host, port, password, db, ttlHours, err := GetRedisConfig()
		require.NoError(t, err)
		assert.Equal(t, "localhost", host)
		assert.Equal(t, "6379", port)
		assert.Equal(t, "", password)
		assert.Equal(t, 0, db) // should fall back to default
		assert.Equal(t, 24, ttlHours)
	})

	t.Run("With invalid REDIS_TTL_HOURS value", func(t *testing.T) {
		os.Setenv("REDIS_TTL_HOURS", "invalid")
		os.Unsetenv("REDIS_HOST")
		os.Unsetenv("REDIS_PORT")
		os.Unsetenv("REDIS_PASSWORD")
		os.Unsetenv("REDIS_DB")

		host, port, password, db, ttlHours, err := GetRedisConfig()
		require.NoError(t, err)
		assert.Equal(t, "localhost", host)
		assert.Equal(t, "6379", port)
		assert.Equal(t, "", password)
		assert.Equal(t, 0, db)
		assert.Equal(t, 24, ttlHours) // should fall back to default
	})

	t.Run("With negative REDIS_TTL_HOURS value", func(t *testing.T) {
		os.Setenv("REDIS_TTL_HOURS", "-5")
		os.Unsetenv("REDIS_HOST")
		os.Unsetenv("REDIS_PORT")
		os.Unsetenv("REDIS_PASSWORD")
		os.Unsetenv("REDIS_DB")

		host, port, password, db, ttlHours, err := GetRedisConfig()
		require.NoError(t, err)
		assert.Equal(t, "localhost", host)
		assert.Equal(t, "6379", port)
		assert.Equal(t, "", password)
		assert.Equal(t, 0, db)
		assert.Equal(t, 24, ttlHours) // should fall back to default for negative values
	})

	t.Run("With zero REDIS_TTL_HOURS value", func(t *testing.T) {
		os.Setenv("REDIS_TTL_HOURS", "0")
		os.Unsetenv("REDIS_HOST")
		os.Unsetenv("REDIS_PORT")
		os.Unsetenv("REDIS_PASSWORD")
		os.Unsetenv("REDIS_DB")

		host, port, password, db, ttlHours, err := GetRedisConfig()
		require.NoError(t, err)
		assert.Equal(t, "localhost", host)
		assert.Equal(t, "6379", port)
		assert.Equal(t, "", password)
		assert.Equal(t, 0, db)
		assert.Equal(t, 24, ttlHours) // should fall back to default for zero values
	})
}

func TestGetKafkaURI_WithEnvironmentVariables(t *testing.T) {
	// Save original environment
	originalEnv := os.Getenv("KAFKA_URI")
	defer func() {
		if originalEnv == "" {
			os.Unsetenv("KAFKA_URI")
		} else {
			os.Setenv("KAFKA_URI", originalEnv)
		}
	}()

	t.Run("With KAFKA_URI set", func(t *testing.T) {
		os.Setenv("KAFKA_URI", "kafka.example.com:9092")

		uri, err := GetKafkaURI()
		require.NoError(t, err)
		assert.Equal(t, "kafka.example.com:9092", uri)
	})

	t.Run("With no KAFKA_URI set (default)", func(t *testing.T) {
		os.Unsetenv("KAFKA_URI")

		uri, err := GetKafkaURI()
		require.NoError(t, err)
		assert.Equal(t, "localhost:9092", uri)
	})
}

func TestGetGRPCEndpoint_WithEnvironmentVariables(t *testing.T) {
	// Save original environment
	originalEnv := os.Getenv("GRPC_ENDPOINT")
	defer func() {
		if originalEnv == "" {
			os.Unsetenv("GRPC_ENDPOINT")
		} else {
			os.Setenv("GRPC_ENDPOINT", originalEnv)
		}
	}()

	t.Run("With GRPC_ENDPOINT set", func(t *testing.T) {
		os.Setenv("GRPC_ENDPOINT", "grpc.example.com:50051")

		endpoint, err := GetGRPCEndpoint()
		require.NoError(t, err)
		assert.Equal(t, "grpc.example.com:50051", endpoint)
	})

	t.Run("With no GRPC_ENDPOINT set (default)", func(t *testing.T) {
		os.Unsetenv("GRPC_ENDPOINT")

		endpoint, err := GetGRPCEndpoint()
		require.NoError(t, err)
		assert.Equal(t, "localhost:50051", endpoint)
	})
}

func TestGetRestRateLimit_WithEnvironmentVariables(t *testing.T) {
	// Save original environment
	originalEnv := os.Getenv("REST_RATE_LIMIT")
	defer func() {
		if originalEnv == "" {
			os.Unsetenv("REST_RATE_LIMIT")
		} else {
			os.Setenv("REST_RATE_LIMIT", originalEnv)
		}
	}()

	t.Run("With REST_RATE_LIMIT set", func(t *testing.T) {
		os.Setenv("REST_RATE_LIMIT", "200")

		rate, err := GetRestRateLimit()
		require.NoError(t, err)
		assert.Equal(t, int64(200), rate)
	})

	t.Run("With no REST_RATE_LIMIT set (default)", func(t *testing.T) {
		os.Unsetenv("REST_RATE_LIMIT")

		rate, err := GetRestRateLimit()
		require.NoError(t, err)
		assert.Equal(t, int64(100), rate)
	})

	t.Run("With invalid REST_RATE_LIMIT value", func(t *testing.T) {
		os.Setenv("REST_RATE_LIMIT", "invalid")

		rate, err := GetRestRateLimit()
		require.Error(t, err)
		assert.Contains(t, err.Error(), "invalid REST_RATE_LIMIT value")
		assert.Equal(t, int64(0), rate)
	})
}

func TestLoadEnv_DefaultFile(t *testing.T) {
	// Test loading default .env file
	err := LoadEnv()
	// This might fail if .env doesn't exist, which is expected
	// We're just testing that the function doesn't panic
	assert.NotPanics(t, func() { LoadEnv() })
	_ = err // We don't assert on error since .env might not exist
}

func TestLoadEnvFile_WithValidFile(t *testing.T) {
	// Create a temporary .env file
	tempFile := "test.env"
	content := "TEST_VAR=test_value\nANOTHER_VAR=another_value\n"

	err := os.WriteFile(tempFile, []byte(content), 0644)
	require.NoError(t, err)
	defer os.Remove(tempFile)

	// Test loading the file
	err = LoadEnvFile(tempFile)
	require.NoError(t, err)

	// Verify the environment variables were loaded
	assert.Equal(t, "test_value", os.Getenv("TEST_VAR"))
	assert.Equal(t, "another_value", os.Getenv("ANOTHER_VAR"))

	// Clean up
	os.Unsetenv("TEST_VAR")
	os.Unsetenv("ANOTHER_VAR")
}

func TestLoadEnvFile_WithNonExistentFile(t *testing.T) {
	// Test loading a non-existent file
	err := LoadEnvFile("nonexistent.env")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "failed to load .env file")
}

func TestLoadEnvFile_WithEmptyFile(t *testing.T) {
	// Create an empty .env file
	tempFile := "empty.env"
	err := os.WriteFile(tempFile, []byte(""), 0644)
	require.NoError(t, err)
	defer os.Remove(tempFile)

	// Test loading the empty file
	err = LoadEnvFile(tempFile)
	require.NoError(t, err) // Empty file should not cause an error
}

func TestLoadEnvFile_WithInvalidContent(t *testing.T) {
	// Create a .env file with invalid content
	tempFile := "invalid.env"
	content := "INVALID_LINE_WITHOUT_EQUALS\nANOTHER_INVALID_LINE\n"

	err := os.WriteFile(tempFile, []byte(content), 0644)
	require.NoError(t, err)
	defer os.Remove(tempFile)

	// Test loading the file with invalid content
	err = LoadEnvFile(tempFile)
	// This should error as godotenv is strict with invalid lines
	require.Error(t, err)
	assert.Contains(t, err.Error(), "failed to load .env file")
}

func TestEnvironmentVariableEdgeCases(t *testing.T) {
	t.Run("Empty string values", func(t *testing.T) {
		os.Setenv("MONGO_URI", "")
		os.Unsetenv("MONGO_USER")
		os.Unsetenv("MONGO_PASSWORD")
		os.Unsetenv("MONGO_HOST")
		os.Unsetenv("MONGO_PORT")

		uri, err := GetMongoURI()
		require.NoError(t, err)
		assert.Equal(t, "mongodb://admin:password@localhost:27017", uri)
	})

	t.Run("Whitespace values", func(t *testing.T) {
		os.Setenv("REDIS_HOST", "  ")
		os.Unsetenv("REDIS_PORT")
		os.Unsetenv("REDIS_PASSWORD")
		os.Unsetenv("REDIS_DB")
		os.Unsetenv("REDIS_TTL_HOURS")

		host, port, password, db, ttlHours, err := GetRedisConfig()
		require.NoError(t, err)
		assert.Equal(t, "  ", host) // Should preserve whitespace
		assert.Equal(t, "6379", port)
		assert.Equal(t, "", password)
		assert.Equal(t, 0, db)
		assert.Equal(t, 24, ttlHours)
	})

	t.Run("Special characters in values", func(t *testing.T) {
		os.Setenv("MONGO_PASSWORD", "p@ssw0rd!@#$%^&*()")
		os.Unsetenv("MONGO_URI")
		os.Unsetenv("MONGO_USER")
		os.Unsetenv("MONGO_HOST")
		os.Unsetenv("MONGO_PORT")

		uri, err := GetMongoURI()
		require.NoError(t, err)
		assert.Contains(t, uri, "p@ssw0rd!@#$%^&*()")
	})
}

func TestDefaultValues(t *testing.T) {
	// Unset all environment variables to test defaults
	envVars := []string{
		"MONGO_URI", "MONGO_USER", "MONGO_PASSWORD", "MONGO_HOST", "MONGO_PORT",
		"REDIS_HOST", "REDIS_PORT", "REDIS_PASSWORD", "REDIS_DB", "REDIS_TTL_HOURS",
		"KAFKA_URI", "GRPC_ENDPOINT", "REST_RATE_LIMIT",
	}

	for _, env := range envVars {
		os.Unsetenv(env)
	}

	t.Run("MongoDB defaults", func(t *testing.T) {
		uri, err := GetMongoURI()
		require.NoError(t, err)
		assert.Equal(t, "mongodb://admin:password@localhost:27017", uri)
	})

	t.Run("Redis defaults", func(t *testing.T) {
		host, port, password, db, ttlHours, err := GetRedisConfig()
		require.NoError(t, err)
		assert.Equal(t, "localhost", host)
		assert.Equal(t, "6379", port)
		assert.Equal(t, "", password)
		assert.Equal(t, 0, db)
		assert.Equal(t, 24, ttlHours)
	})

	t.Run("Kafka defaults", func(t *testing.T) {
		uri, err := GetKafkaURI()
		require.NoError(t, err)
		assert.Equal(t, "localhost:9092", uri)
	})

	t.Run("gRPC defaults", func(t *testing.T) {
		endpoint, err := GetGRPCEndpoint()
		require.NoError(t, err)
		assert.Equal(t, "localhost:50051", endpoint)
	})

	t.Run("REST rate limit defaults", func(t *testing.T) {
		rate, err := GetRestRateLimit()
		require.NoError(t, err)
		assert.Equal(t, int64(100), rate)
	})
}

func TestEnvironmentVariablePriority(t *testing.T) {
	// Test that MONGO_URI takes priority over individual components
	os.Setenv("MONGO_URI", "mongodb://uri:uri@uri:27017")
	os.Setenv("MONGO_USER", "user")
	os.Setenv("MONGO_PASSWORD", "pass")
	os.Setenv("MONGO_HOST", "host")
	os.Setenv("MONGO_PORT", "27018")
	defer func() {
		os.Unsetenv("MONGO_URI")
		os.Unsetenv("MONGO_USER")
		os.Unsetenv("MONGO_PASSWORD")
		os.Unsetenv("MONGO_HOST")
		os.Unsetenv("MONGO_PORT")
	}()

	uri, err := GetMongoURI()
	require.NoError(t, err)
	assert.Equal(t, "mongodb://uri:uri@uri:27017", uri)
	// Individual components should be ignored when MONGO_URI is set
}
