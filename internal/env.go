package internal

import (
	"errors"
	"fmt"
	"os"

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
)

func (key EnvKey) GetValue() (string, error) {
	value := os.Getenv(string(key))
	if value == "" {
		return "", errors.New("Environment variable " + string(key) + " is not set !")
	}
	return value, nil
}

func GetMongoURI() (string, error) {
	// Try to get MONGO_URI first
	if uri := os.Getenv(string(MongoURI)); uri != "" {
		return uri, nil
	}

	// Build from individual components
	user, err := MongoUser.GetValue()
	if err != nil {
		return "", err
	}

	password, err := MongoPassword.GetValue()
	if err != nil {
		return "", err
	}

	host, err := MongoHost.GetValue()
	if err != nil {
		return "", err
	}

	port, err := MongoPort.GetValue()
	if err != nil {
		return "", err
	}

	uri := fmt.Sprintf("mongodb://%s:%s@%s:%s", user, password, host, port)
	return uri, nil
}

// LoadEnvFile loads environment variables from a .env file using godotenv
func LoadEnvFile(filename string) error {
	err := godotenv.Load(filename)
	if err != nil {
		return fmt.Errorf("failed to load .env file: %w", err)
	}
	return nil
}

// LoadEnv loads environment variables from .env file (default: .env)
func LoadEnv() error {
	return LoadEnvFile(".env")
}
