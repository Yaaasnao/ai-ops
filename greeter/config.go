package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/ssm"
)

// Config holds all configuration for the application
type Config struct {
	AgentURL           string
	AgentPath          string
	DynamoDBTable      string
	SlackToken         string
	SlackSigningSecret string
	Duration           int64 // Duration in seconds for conversation records
	Port               int
	Debug              bool
}

type User struct {
	UserID   string `yaml:"user_id"`
	UserName string `yaml:"user_name"`
}

// LoadConfig loads configuration from environment variables
func LoadConfig() (*Config, error) {
	// Initialize Parameter Store client
	paramClient, err := NewParameterStoreClient()
	if err != nil {
		log.Printf("Warning: Failed to initialize Parameter Store client: %v", err)
		log.Printf("Falling back to environment variables only")
		paramClient = nil
	}

	// Get Slack Token (from Parameter Store if ARN/path is provided)
	slackTokenEnv := getEnvOrDefault("SLACK_BOT_TOKEN", "")
	slackToken, err := getParameterStoreValue(slackTokenEnv, paramClient)
	if err != nil {
		return nil, fmt.Errorf("failed to get Slack token: %w", err)
	}

	// Get Slack Signing Secret (from Parameter Store if ARN/path is provided)
	slackSigningSecretEnv := getEnvOrDefault("SLACK_SIGNING_SECRET", "")
	slackSigningSecret, err := getParameterStoreValue(slackSigningSecretEnv, paramClient)
	if err != nil {
		return nil, fmt.Errorf("failed to get Slack signing secret: %w", err)
	}

	config := &Config{
		AgentURL:           getEnvOrDefault("AGENT_BACKEND_URL", ""),
		AgentPath:          getEnvOrDefault("AGENT_BACKEND_PATH", "/analyze"),
		DynamoDBTable:      getEnvOrDefault("DYNAMODB_TABLE_NAME", "conversations"),
		SlackToken:         slackToken,
		SlackSigningSecret: slackSigningSecret,
		Port:               getEnvAsInt("PORT", 8080),
		Debug:              getEnvAsBool("DEBUG", false),
		Duration:           getEnvAsInt64("CONVERSATION_DURATION", 3600), // デフォルトは1時間
	}

	// 必須環境変数の検証
	if err := config.Validate(); err != nil {
		return nil, fmt.Errorf("config validation failed: %w", err)
	}

	return config, nil
}

// Validate checks if all required configuration is present
func (c *Config) Validate() error {
	if c.AgentURL == "" {
		return fmt.Errorf("AGENT_BACKEND_URL is required")
	}
	if c.SlackToken == "" {
		return fmt.Errorf("SLACK_BOT_TOKEN is required")
	}
	if c.SlackSigningSecret == "" {
		return fmt.Errorf("SLACK_SIGNING_SECRET is required")
	}
	if c.Port <= 0 || c.Port > 65535 {
		return fmt.Errorf("PORT must be between 1 and 65535")
	}

	return nil
}

func getEnvOrDefault(key, defaultValue string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return defaultValue
}

func getEnvAsInt(key string, defaultValue int) int {
	valueStr := getEnvOrDefault(key, fmt.Sprintf("%d", defaultValue))
	value, err := strconv.Atoi(valueStr)
	if err != nil {
		return defaultValue
	}
	return value
}

func getEnvAsBool(key string, defaultValue bool) bool {
	valueStr := getEnvOrDefault(key, fmt.Sprintf("%t", defaultValue))
	value, err := strconv.ParseBool(valueStr)
	if err != nil {
		return defaultValue
	}
	return value
}

// getEnvAsInt64 retrieves an environment variable as int64 or returns the default value.
func getEnvAsInt64(key string, defaultValue int64) int64 {
	valueStr := getEnvOrDefault(key, fmt.Sprintf("%d", defaultValue))
	value, err := strconv.ParseInt(valueStr, 10, 64)
	if err != nil {
		return defaultValue
	}
	return value
}

// handleError logs the error and sends HTTP error response
func handleError(w http.ResponseWriter, message string, statusCode int) {
	log.Printf("Error: %s", message)
	http.Error(w, message, statusCode)
}

// ParameterStoreClient wraps AWS SSM client for parameter retrieval
type ParameterStoreClient struct {
	client *ssm.Client
}

// NewParameterStoreClient creates a new Parameter Store client
func NewParameterStoreClient() (*ParameterStoreClient, error) {
	cfg, err := config.LoadDefaultConfig(context.TODO())
	if err != nil {
		return nil, fmt.Errorf("failed to load AWS config: %w", err)
	}

	return &ParameterStoreClient{
		client: ssm.NewFromConfig(cfg),
	}, nil
}

// GetParameter retrieves a parameter from Parameter Store
func (p *ParameterStoreClient) GetParameter(parameterName string, withDecryption bool) (string, error) {
	input := &ssm.GetParameterInput{
		Name:           aws.String(parameterName),
		WithDecryption: aws.Bool(withDecryption),
	}

	result, err := p.client.GetParameter(context.TODO(), input)
	if err != nil {
		return "", fmt.Errorf("failed to get parameter %s: %w", parameterName, err)
	}

	if result.Parameter == nil || result.Parameter.Value == nil {
		return "", fmt.Errorf("parameter %s has no value", parameterName)
	}

	return *result.Parameter.Value, nil
}

// getParameterStoreValue retrieves value from Parameter Store if the value starts with "arn:aws:ssm"
func getParameterStoreValue(value string, paramClient *ParameterStoreClient) (string, error) {
	// Check if the value is a Parameter Store ARN or name
	if strings.HasPrefix(value, "arn:aws:ssm") || strings.HasPrefix(value, "/") {
		if paramClient == nil {
			return "", fmt.Errorf("parameter store client not initialized")
		}
		return paramClient.GetParameter(value, true) // true for SecureString decryption
	}
	return value, nil
}
