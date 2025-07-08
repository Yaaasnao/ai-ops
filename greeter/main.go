package main

import (
	"context"
	"fmt"
	"log"
	"net/http"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

const (
	// DefaultPort is the default port for the HTTP server
	DefaultPort = 8080
	// HealthCheckPath is the path for health check endpoint
	HealthCheckPath = "/health"
	// SlackEventsPath is the path for Slack events endpoint
	SlackEventsPath = "/slack/events"
	// SlackCallbackPath is the path for agent callback endpoint
	SlackCallbackPath = "/slack/agent-callback"
	// HealthCheckResponse is the response for health check
	HealthCheckResponse = "OK"
)

// Global variables for application dependencies
var (
	appConfig    *Config
	awsConfig    aws.Config
	dynamoClient *dynamodb.Client
	tableBasics  *TableBasics
)

// init initializes the application dependencies
func init() {
	log.Println("Initializing application...")

	// Load application configuration
	if err := initializeConfig(); err != nil {
		log.Fatalf("Failed to initialize configuration: %v", err)
	}

	// Initialize AWS services
	if err := initializeAWS(); err != nil {
		log.Fatalf("Failed to initialize AWS services: %v", err)
	}

	// Initialize DynamoDB table operations
	initializeDynamoDB()

	log.Println("Application initialized successfully")
}

// requestLogger logs detailed request information for debugging
func requestLogger(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		log.Printf("=== INCOMING REQUEST ===")
		log.Printf("Method: %s", r.Method)
		log.Printf("URL: %s", r.URL.String())
		log.Printf("Path: %s", r.URL.Path)
		log.Printf("Host: %s", r.Host)
		log.Printf("RemoteAddr: %s", r.RemoteAddr)

		// Log important headers
		log.Printf("Headers:")
		for name, values := range r.Header {
			for _, value := range values {
				log.Printf("  %s: %s", name, value)
			}
		}
		log.Printf("========================")

		next.ServeHTTP(w, r)
	})
}

// setupRouter configures the HTTP router with middleware and routes
func setupRouter() http.Handler {
	mux := chi.NewRouter()

	// Add custom request logging middleware first
	mux.Use(requestLogger)

	// Add standard middleware
	mux.Use(middleware.Logger)
	mux.Use(middleware.Recoverer)

	// Log registered routes
	log.Printf("Registering HTTP routes...")

	// Register routes with both original paths and potential API Gateway paths
	mux.Post(SlackCallbackPath, handleAgentCallback)
	mux.Post(SlackEventsPath, handleSlackEvents)
	mux.Get(HealthCheckPath, handleHealth)

	// Also handle potential API Gateway stage prefixed paths
	mux.Post("/prod"+SlackCallbackPath, handleAgentCallback)
	mux.Post("/prod"+SlackEventsPath, handleSlackEvents)
	mux.Get("/prod"+HealthCheckPath, handleHealth)

	// Handle potential root level paths without prefix
	mux.Post("/slack/events", handleSlackEvents)
	mux.Get("/health", handleHealth)

	log.Printf("- POST %s (Agent Callback)", SlackCallbackPath)
	log.Printf("- POST %s (Slack Events)", SlackEventsPath)
	log.Printf("- GET %s (Health Check)", HealthCheckPath)
	log.Printf("- Also registered /prod prefixed routes for API Gateway")
	log.Printf("- Also registered root level routes")

	return mux
}

// handleHealth responds to health check requests
func handleHealth(w http.ResponseWriter, r *http.Request) {
	log.Printf("Health check request received from: %s", r.RemoteAddr)
	log.Printf("Health check path: %s", r.URL.Path)
	log.Printf("Health check host: %s", r.Host)

	w.Header().Set("Content-Type", "text/plain")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(HealthCheckResponse))

	log.Printf("Health check response sent successfully")
}

// initializeConfig loads the application configuration
func initializeConfig() error {
	var err error
	appConfig, err = LoadConfig()
	if err != nil {
		return fmt.Errorf("failed to load application config: %w", err)
	}

	log.Printf("Configuration loaded successfully")
	log.Printf("- Agent URL: %s", appConfig.AgentURL)
	log.Printf("- DynamoDB Table: %s", appConfig.DynamoDBTable)
	log.Printf("- Port: %d", appConfig.Port)
	log.Printf("- Debug Mode: %t", appConfig.Debug)

	return nil
}

// initializeAWS initializes AWS configuration and services
func initializeAWS() error {
	var err error
	awsConfig, err = config.LoadDefaultConfig(context.TODO())
	if err != nil {
		return fmt.Errorf("unable to load AWS SDK config: %w", err)
	}

	log.Printf("AWS configuration loaded successfully")
	return nil
}

// initializeDynamoDB initializes DynamoDB client and table operations
func initializeDynamoDB() {
	dynamoClient = dynamodb.NewFromConfig(awsConfig)
	tableBasics = NewTableBasics(dynamoClient, appConfig.DynamoDBTable)

	log.Printf("DynamoDB client initialized for table: %s", appConfig.DynamoDBTable)
}

// getServerPort returns the configured server port or default port
func getServerPort() int {
	port := appConfig.Port
	if port == 0 {
		port = DefaultPort
		log.Printf("Using default port %d", port)
	}
	return port
}

// main starts the HTTP server
func main() {
	log.Println("Starting Slack Bot Server...")

	// Setup HTTP router
	handler := setupRouter()

	// Determine server port
	port := getServerPort()

	// Start server
	serverAddress := fmt.Sprintf(":%d", port)
	log.Printf("Server starting on port %d", port)
	log.Printf("Health check available at: http://localhost%s%s", serverAddress, HealthCheckPath)
	log.Printf("Slack events endpoint: http://localhost%s%s", serverAddress, SlackEventsPath)
	log.Printf("Agent callback endpoint: http://localhost%s%s", serverAddress, SlackCallbackPath)

	if err := http.ListenAndServe(serverAddress, handler); err != nil {
		log.Fatalf("Server failed to start: %v", err)
	}
}
