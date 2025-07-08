package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/slack-go/slack"
)

const (
	// MessageEventType is the event type for Slack messages
	MessageEventType = "message"
	// ContentTypeJSON is the content type for JSON requests
	ContentTypeJSON = "application/json"
	// ResponseOK is the standard OK response
	ResponseOK = "OK"
)

// getConfig retrieves the global configuration instance
func getConfig() *Config {
	if appConfig == nil {
		panic("Config not initialized. Make sure LoadConfig() is called in main or init function")
	}
	return appConfig
}

// handleMessageEvent processes Slack message events and forwards them to AI agent
func handleMessageEvent(rawInput SlackRawInput) error {
	// Skip non-message events
	if !isMessageEvent(rawInput.Event.Type) {
		return nil
	}

	// Skip bot messages to prevent infinite loops
	if rawInput.Event.Subtype == "bot_message" {
		log.Printf("Ignoring bot message to prevent infinite loop")
		return nil
	}

	// Skip messages from our own bot user (additional safety)
	if rawInput.Event.User == "" {
		log.Printf("Ignoring message with empty user (likely bot message)")
		return nil
	}

	log.Printf("Processing message event from channel %s, user %s, message: %s",
		rawInput.Event.Channel, rawInput.Event.User, rawInput.Event.Text)

	// Create conversation record
	conversationRecord := createConversationRecord(rawInput.Event)

	// Get conversation history
	history, err := getConversationHistoryForRecord(conversationRecord)
	if err != nil {
		log.Printf("Warning: Failed to get conversation history: %v", err)
		// Continue processing with empty history
		history = []History{}
	}

	// Ensure history is never nil
	if history == nil {
		history = []History{}
	}

	// Prepare agent input
	agentInput := AgentInput{
		ConversationRecord: conversationRecord,
		PromptHistory:      history,
	}

	// Send to AI agent
	if err := sendToAIAgent(agentInput); err != nil {
		return fmt.Errorf("failed to get AI response: %w", err)
	}

	log.Printf("Successfully sent message to AI agent for processing")
	return nil
}

// handleAgentCallback processes callbacks from the AI agent
func handleAgentCallback(w http.ResponseWriter, r *http.Request) {
	log.Printf("Received callback from AI agent")

	// Parse agent response
	agentOutput, err := parseAgentResponse(r)
	if err != nil {
		log.Printf("Failed to parse agent response: %v", err)
		http.Error(w, "could not parse request body", http.StatusBadRequest)
		return
	}

	// Validate response
	if err := validateAgentResponse(agentOutput); err != nil {
		log.Printf("Invalid agent response: %v", err)
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	// Save to database
	if err := saveConversationRecord(agentOutput.ConversationRecord); err != nil {
		log.Printf("Failed to save conversation to DynamoDB: %v", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	// Send message to Slack
	if err := sendSlackMessage(agentOutput.ConversationRecord, agentOutput.Response); err != nil {
		log.Printf("Failed to send message to Slack: %v", err)
		http.Error(w, "Failed to post message to Slack channel", http.StatusInternalServerError)
		return
	}

	log.Printf("Successfully processed agent callback")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(ResponseOK))
}

// postMessage sends a message to Slack channel with proper threading
func postMessage(conversationRecord ConversationRecord, message string) error {
	config := getConfig()
	api := slack.New(config.SlackToken)

	// Extract clean text from AI response
	cleanMessage := extractCleanMessage(message)

	// Prepare message options
	options := []slack.MsgOption{
		slack.MsgOptionText(cleanMessage, false),
		slack.MsgOptionTS(conversationRecord.ThreadTimestamp),
	}

	// Send message
	_, _, err := api.PostMessage(conversationRecord.ChannelID, options...)
	if err != nil {
		return fmt.Errorf("failed to post message to Slack channel %s: %w",
			conversationRecord.ChannelID, err)
	}

	log.Printf("Successfully sent message to Slack channel %s", conversationRecord.ChannelID)
	return nil
}

// postAgent sends agent input to the AI agent backend
func postAgent(config *Config, agentInput AgentInput) error {
	// Marshal request body
	body, err := json.Marshal(agentInput)
	if err != nil {
		return fmt.Errorf("failed to marshal agent input: %w", err)
	}

	// Construct URL
	url := config.AgentURL + config.AgentPath
	log.Printf("Sending request to AI agent at %s", url)

	// Send HTTP request
	resp, err := http.Post(url, ContentTypeJSON, strings.NewReader(string(body)))
	if err != nil {
		return fmt.Errorf("failed to send request to AI agent: %w", err)
	}
	defer resp.Body.Close()

	// Check response status
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("AI agent returned non-200 status: %d", resp.StatusCode)
	}

	log.Printf("AI agent response status: %d", resp.StatusCode)
	return nil
}

// GetConversationHistory retrieves conversation history from DynamoDB within timespan
func GetConversationHistory(record ConversationRecord, timespan time.Duration) ([]History, error) {
	var histories []History

	// Calculate time range
	endTime := time.Now().Unix()
	startTime := endTime - int64(timespan.Seconds())

	log.Printf("Retrieving conversation history for thread %s from %d to %d",
		record.ThreadHash, startTime, endTime)

	// Get conversation records from DynamoDB
	ctx := context.TODO()
	records, err := tableBasics.GetConversationHistory(ctx, record.ThreadHash, startTime, endTime)
	if err != nil {
		log.Printf("Failed to retrieve conversation history: %v", err)
		return []History{}, fmt.Errorf("failed to get conversation history: %w", err)
	}

	// Convert to history format
	for _, item := range records {
		histories = append(histories, History{
			UserMessage: item.UserMessage,
			Response:    item.Conclusion,
		})
	}

	log.Printf("Retrieved %d conversation records", len(histories))
	return histories, nil
}

// isMessageEvent checks if the event type is a message event
func isMessageEvent(eventType string) bool {
	return eventType == MessageEventType
}

// createConversationRecord creates a conversation record from Slack event
func createConversationRecord(event Event) ConversationRecord {
	return ConversationRecord{
		ThreadHash:      GenerateThreadHash(event.Channel, event.Timestamp),
		ReceivedAt:      time.Now().Unix(),
		ChannelID:       event.Channel,
		ThreadTimestamp: event.Timestamp,
		UserMessage:     event.Text,
		Conclusion:      "", // AI response will be set later
	}
}

// getConversationHistoryForRecord retrieves conversation history for a record
func getConversationHistoryForRecord(record ConversationRecord) ([]History, error) {
	timespan := time.Duration(getConfig().Duration) * time.Second
	return GetConversationHistory(record, timespan)
}

// sendToAIAgent sends the conversation to the AI agent
func sendToAIAgent(agentInput AgentInput) error {
	return postAgent(appConfig, agentInput)
}

// parseAgentResponse parses the agent response from HTTP request
func parseAgentResponse(r *http.Request) (*AgentOutput, error) {
	var agentOutput AgentOutput

	body, err := io.ReadAll(r.Body)
	if err != nil {
		return nil, fmt.Errorf("could not read request body: %w", err)
	}

	log.Printf("=== Received Agent Response ===")
	log.Printf("Raw response body: %s", string(body))
	log.Printf("===============================")

	if err := json.Unmarshal(body, &agentOutput); err != nil {
		return nil, fmt.Errorf("could not decode request body: %w", err)
	}

	log.Printf("=== Parsed Agent Output ===")
	log.Printf("Response: '%s'", agentOutput.Response)
	log.Printf("ConversationRecord.ThreadHash: '%s'", agentOutput.ConversationRecord.ThreadHash)
	log.Printf("ConversationRecord.ReceivedAt: %d", agentOutput.ConversationRecord.ReceivedAt)
	log.Printf("ConversationRecord.ChannelID: '%s'", agentOutput.ConversationRecord.ChannelID)
	log.Printf("ConversationRecord.ThreadTimestamp: '%s'", agentOutput.ConversationRecord.ThreadTimestamp)
	log.Printf("ConversationRecord.UserMessage: '%s'", agentOutput.ConversationRecord.UserMessage)
	log.Printf("ConversationRecord.Conclusion: '%s'", agentOutput.ConversationRecord.Conclusion)
	log.Printf("===========================")

	return &agentOutput, nil
}

// validateAgentResponse validates the agent response
func validateAgentResponse(agentOutput *AgentOutput) error {
	if agentOutput.Response == "" {
		return fmt.Errorf("response is empty")
	}

	// ConversationRecordの必須フィールドをチェック
	record := agentOutput.ConversationRecord
	if record.ThreadHash == "" {
		return fmt.Errorf("conversation_record.thread_hash is empty")
	}
	if record.ReceivedAt == 0 {
		return fmt.Errorf("conversation_record.received_at is zero")
	}
	if record.ChannelID == "" {
		return fmt.Errorf("conversation_record.channel_id is empty")
	}
	if record.UserMessage == "" {
		return fmt.Errorf("conversation_record.user_message is empty")
	}

	return nil
}

// saveConversationRecord saves the conversation record to DynamoDB
func saveConversationRecord(record ConversationRecord) error {
	log.Printf("=== Saving conversation record to DynamoDB ===")
	log.Printf("ThreadHash: '%s'", record.ThreadHash)
	log.Printf("ReceivedAt: %d", record.ReceivedAt)
	log.Printf("ChannelID: '%s'", record.ChannelID)
	log.Printf("ThreadTimestamp: '%s'", record.ThreadTimestamp)
	log.Printf("UserMessage: '%s'", record.UserMessage)
	log.Printf("Conclusion: '%s'", record.Conclusion)
	log.Printf("==============================================")

	if record.ThreadHash == "" {
		return fmt.Errorf("thread_hash is empty")
	}
	if record.ReceivedAt == 0 {
		return fmt.Errorf("received_at is zero")
	}

	return tableBasics.AddConversationRecord(context.TODO(), record)
}

// sendSlackMessage sends a message to Slack
func sendSlackMessage(record ConversationRecord, message string) error {
	return postMessage(record, message)
}
