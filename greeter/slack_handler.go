package main

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"
)

const (
	// SlackRequestTimeoutSeconds defines the maximum age of a Slack request in seconds
	SlackRequestTimeoutSeconds = 300
	// SlackRetryHeader is the header name for Slack retry requests
	SlackRetryHeader = "X-Slack-Retry-Num"
	// SlackTimestampHeader is the header name for Slack request timestamp
	SlackTimestampHeader = "X-Slack-Request-Timestamp"
	// SlackSignatureHeader is the header name for Slack signature
	SlackSignatureHeader = "X-Slack-Signature"
	// SlackSignatureVersion is the version prefix for Slack signatures
	SlackSignatureVersion = "v0"
	// URLVerificationEvent is the event type for URL verification
	URLVerificationEvent = "url_verification"
)

// handleSlackEvents processes incoming Slack events and validates requests
func handleSlackEvents(w http.ResponseWriter, r *http.Request) {
	log.Printf("=== SLACK EVENTS HANDLER ===")
	log.Printf("Slack event request received from: %s", r.RemoteAddr)
	log.Printf("Slack event path: %s", r.URL.Path)
	log.Printf("Slack event host: %s", r.Host)
	log.Printf("Slack event method: %s", r.Method)

	// Log Slack-specific headers
	log.Printf("Slack Headers:")
	log.Printf("  X-Slack-Request-Timestamp: %s", r.Header.Get(SlackTimestampHeader))
	log.Printf("  X-Slack-Signature: %s", r.Header.Get(SlackSignatureHeader))
	log.Printf("  X-Slack-Retry-Num: %s", r.Header.Get(SlackRetryHeader))
	log.Printf("=============================")

	// Handle retry requests early to avoid duplicate processing
	if isRetryRequest(r) {
		log.Printf("Detected Slack retry request, returning OK")
		w.WriteHeader(http.StatusOK)
		return
	}

	// Validate Slack request signature before processing
	if err := validateSlackRequest(r); err != nil {
		log.Printf("Slack request validation failed: %v", err)
		handleError(w, fmt.Sprintf("invalid Slack request: %v", err), http.StatusUnauthorized)
		return
	}

	// Read and log request body
	body, err := readRequestBody(r)
	if err != nil {
		log.Printf("Failed to read request body: %v", err)
		handleError(w, "could not read request body", http.StatusBadRequest)
		return
	}

	// Parse Slack event payload
	rawInput, err := parseSlackEvent(body)
	if err != nil {
		log.Printf("Failed to parse Slack event: %v", err)
		handleError(w, "could not decode request body", http.StatusBadRequest)
		return
	}

	log.Printf("Parsed Slack event - Type: %s, Challenge: %s", rawInput.Type, rawInput.Challenge)

	// Handle different event types
	if shouldIgnoreEvent(rawInput) {
		w.WriteHeader(http.StatusOK)
		return
	}

	if isURLVerificationEvent(rawInput) {
		handleURLVerification(w, rawInput)
		return
	}

	// Process message event
	if err := handleMessageEvent(*rawInput); err != nil {
		log.Printf("Error handling message event: %v", err)
		handleError(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	log.Printf("Successfully handled Slack event: %v", rawInput.Event)
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("OK"))
}

// validateSlackRequest validates the Slack request signature and timestamp
func validateSlackRequest(r *http.Request) error {
	// Extract required headers
	timestamp := r.Header.Get(SlackTimestampHeader)
	signature := r.Header.Get(SlackSignatureHeader)

	if timestamp == "" || signature == "" {
		return fmt.Errorf("missing required Slack headers")
	}

	// Validate timestamp to prevent replay attacks
	if err := validateTimestamp(timestamp); err != nil {
		return fmt.Errorf("timestamp validation failed: %w", err)
	}

	// Validate signature
	if err := validateSignature(r, signature, timestamp); err != nil {
		return fmt.Errorf("signature validation failed: %w", err)
	}

	return nil
}

// validateTimestamp checks if the request timestamp is within acceptable range
func validateTimestamp(timestamp string) error {
	ts, err := strconv.ParseInt(timestamp, 10, 64)
	if err != nil {
		return fmt.Errorf("invalid timestamp format: %w", err)
	}

	if time.Now().Unix()-ts > SlackRequestTimeoutSeconds {
		return fmt.Errorf("request timestamp too old")
	}

	return nil
}

// validateSignature verifies the Slack request signature
func validateSignature(r *http.Request, signature, timestamp string) error {
	body, err := io.ReadAll(r.Body)
	if err != nil {
		return fmt.Errorf("failed to read request body: %w", err)
	}

	// Restore request body for further processing
	r.Body = io.NopCloser(strings.NewReader(string(body)))

	signingSecret := appConfig.SlackSigningSecret
	if signingSecret == "" {
		return fmt.Errorf("slack signing secret not configured")
	}

	expectedSignature := generateSlackSignature(signingSecret, timestamp, string(body))
	if !hmac.Equal([]byte(signature), []byte(expectedSignature)) {
		return fmt.Errorf("signature mismatch")
	}

	return nil
}

// generateSlackSignature generates the expected Slack signature for request validation
func generateSlackSignature(signingSecret, timestamp, body string) string {
	baseString := fmt.Sprintf("%s:%s:%s", SlackSignatureVersion, timestamp, body)

	h := hmac.New(sha256.New, []byte(signingSecret))
	h.Write([]byte(baseString))

	return fmt.Sprintf("%s=%s", SlackSignatureVersion, hex.EncodeToString(h.Sum(nil)))
}

// isRetryRequest checks if the request is a Slack retry request
func isRetryRequest(r *http.Request) bool {
	retryNum := r.Header.Get(SlackRetryHeader)
	if retryNum != "" {
		log.Printf("Received Slack retry request: %s", retryNum)
		return true
	}
	return false
}

// readRequestBody reads and logs the request body
func readRequestBody(r *http.Request) ([]byte, error) {
	body, err := io.ReadAll(r.Body)
	if err != nil {
		return nil, err
	}

	log.Printf("Received Slack request body: %s", string(body))
	return body, nil
}

// parseSlackEvent parses the Slack event from JSON body
func parseSlackEvent(body []byte) (*SlackRawInput, error) {
	var rawInput SlackRawInput
	if err := json.Unmarshal(body, &rawInput); err != nil {
		return nil, err
	}
	return &rawInput, nil
}

// shouldIgnoreEvent checks if the event should be ignored
func shouldIgnoreEvent(rawInput *SlackRawInput) bool {
	// Ignore events with subtypes (bot messages, file shares, etc.)
	if rawInput.Event.Subtype != "" {
		log.Printf("Ignoring Slack event with subtype: %s", rawInput.Event.Subtype)
		return true
	}

	// Ignore messages without a user (bot messages)
	if rawInput.Event.User == "" {
		log.Printf("Ignoring message with empty user (likely bot message)")
		return true
	}

	// Ignore messages with bot_id (bot messages)
	if rawInput.Event.BotId != "" {
		log.Printf("Ignoring message with bot_id: %s", rawInput.Event.BotId)
		return true
	}

	// Ignore messages with app_id (app/bot messages)
	if rawInput.Event.AppId != "" {
		log.Printf("Ignoring message with app_id: %s", rawInput.Event.AppId)
		return true
	}

	return false
}

// isURLVerificationEvent checks if the event is a URL verification
func isURLVerificationEvent(rawInput *SlackRawInput) bool {
	return rawInput.Type == URLVerificationEvent
}

// handleURLVerification handles URL verification challenges
func handleURLVerification(w http.ResponseWriter, rawInput *SlackRawInput) {
	log.Printf("Handling URL verification challenge: %s", rawInput.Challenge)

	if rawInput.Challenge == "" {
		log.Printf("Error: Empty challenge in URL verification")
		handleError(w, "Empty challenge", http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "text/plain")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(rawInput.Challenge))

	log.Printf("URL verification challenge response sent successfully")
}
