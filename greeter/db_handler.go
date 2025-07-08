package main

import (
	"context"
	"crypto/sha256"
	"fmt"
	"log"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
)

const (
	// DynamoDBAttributeNames defines the attribute names used in DynamoDB operations
	ThreadHashAttribute        = "thread_hash"
	ReceivedTimestampAttribute = "received_at"

	// DynamoDBQueryExpressions defines common query expressions
	ThreadHashCondition = "thread_hash = :threadHash"
	TimeRangeCondition  = "received_at BETWEEN :startTime AND :endTime"
	StartTimeCondition  = "received_at >= :startTime"
	EndTimeCondition    = "received_at <= :endTime"

	// ThreadHashSeparator is used to separate components in thread hash generation
	ThreadHashSeparator = "#"
)

// TableBasics provides DynamoDB operations for conversation records
type TableBasics struct {
	DynamoDbClient DynamoDBAPI // Interface for dependency injection and testing
	TableName      string
}

// DynamoDBAPI defines the interface for DynamoDB operations
// This interface allows for easier testing and mocking
type DynamoDBAPI interface {
	GetItem(ctx context.Context, params *dynamodb.GetItemInput, optFns ...func(*dynamodb.Options)) (*dynamodb.GetItemOutput, error)
	PutItem(ctx context.Context, params *dynamodb.PutItemInput, optFns ...func(*dynamodb.Options)) (*dynamodb.PutItemOutput, error)
	Query(ctx context.Context, params *dynamodb.QueryInput, optFns ...func(*dynamodb.Options)) (*dynamodb.QueryOutput, error)
	Scan(ctx context.Context, params *dynamodb.ScanInput, optFns ...func(*dynamodb.Options)) (*dynamodb.ScanOutput, error)
}

// GetConversationRecord retrieves a specific conversation record by thread hash and timestamp
func (basics TableBasics) GetConversationRecord(ctx context.Context, threadHash string, receivedTimestamp int64) (ConversationRecord, error) {
	var record ConversationRecord

	log.Printf("Retrieving conversation record for thread %s at timestamp %d", threadHash, receivedTimestamp)

	// Create composite key for the record
	key, err := createCompositeKey(threadHash, receivedTimestamp)
	if err != nil {
		return record, fmt.Errorf("failed to create composite key: %w", err)
	}

	// Execute GetItem operation
	response, err := basics.DynamoDbClient.GetItem(ctx, &dynamodb.GetItemInput{
		Key:       key,
		TableName: aws.String(basics.TableName),
	})
	if err != nil {
		log.Printf("Failed to get conversation record: %v", err)
		return record, fmt.Errorf("failed to get conversation record: %w", err)
	}

	// Check if item exists
	if response.Item == nil {
		log.Printf("Conversation record not found for thread %s at timestamp %d", threadHash, receivedTimestamp)
		return record, fmt.Errorf("conversation record not found")
	}

	// Unmarshal the response
	if err := attributevalue.UnmarshalMap(response.Item, &record); err != nil {
		log.Printf("Failed to unmarshal response: %v", err)
		return record, fmt.Errorf("failed to unmarshal response: %w", err)
	}

	log.Printf("Successfully retrieved conversation record")
	return record, nil
}

// AddConversationRecord adds a new conversation record to the DynamoDB table
func (basics TableBasics) AddConversationRecord(ctx context.Context, record ConversationRecord) error {
	log.Printf("Adding conversation record for thread %s", record.ThreadHash)

	cleanMessage := extractCleanMessage(record.Conclusion)
	// Manually create DynamoDB item to ensure correct attribute names
	item := map[string]types.AttributeValue{
		"thread_hash":      &types.AttributeValueMemberS{Value: record.ThreadHash},
		"received_at":      &types.AttributeValueMemberN{Value: fmt.Sprintf("%d", record.ReceivedAt)},
		"channel_id":       &types.AttributeValueMemberS{Value: record.ChannelID},
		"thread_timestamp": &types.AttributeValueMemberS{Value: record.ThreadTimestamp},
		"user_message":     &types.AttributeValueMemberS{Value: record.UserMessage},
		"conclusion":       &types.AttributeValueMemberS{Value: cleanMessage},
	}

	// Log the actual DynamoDB item to debug
	log.Printf("=== DynamoDB Item Debug ===")
	for key, value := range item {
		log.Printf("Key: '%s', Value: %v", key, value)
	}
	log.Printf("==========================")

	// Put the item into the table
	_, err := basics.DynamoDbClient.PutItem(ctx, &dynamodb.PutItemInput{
		TableName: aws.String(basics.TableName),
		Item:      item,
	})
	if err != nil {
		log.Printf("Failed to add conversation record to table: %v", err)
		return fmt.Errorf("failed to add conversation record to table: %w", err)
	}

	log.Printf("Successfully added conversation record to table")
	return nil
}

// GenerateThreadHash generates a unique thread hash from channel and thread identifiers
func GenerateThreadHash(channelID, threadID string) string {
	// Use current timestamp as thread ID if not provided
	if threadID == "" {
		threadID = fmt.Sprintf("%d", time.Now().UnixNano())
	}

	// Create a composite string for hashing
	data := channelID + ThreadHashSeparator + threadID

	// Generate SHA256 hash
	hash := sha256.Sum256([]byte(data))
	hashString := fmt.Sprintf("%x", hash)

	log.Printf("Generated thread hash for channel %s and thread %s: %s", channelID, threadID, hashString)
	return hashString
}

// GetConversationHistory retrieves conversation history for a thread within a time range
func (basics TableBasics) GetConversationHistory(ctx context.Context, threadHash string, startTime, endTime int64) ([]ConversationRecord, error) {
	var records []ConversationRecord

	log.Printf("Retrieving conversation history for thread %s from %d to %d", threadHash, startTime, endTime)

	// Build query condition and attribute values
	keyCondition, expressionAttributeValues := buildTimeRangeCondition(threadHash, startTime, endTime)

	// Marshal expression attribute values
	av, err := createExpressionAttributeValues(expressionAttributeValues)
	if err != nil {
		log.Printf("Failed to create expression attribute values: %v", err)
		return records, fmt.Errorf("failed to create expression attribute values: %w", err)
	}

	// Execute query
	response, err := basics.DynamoDbClient.Query(ctx, &dynamodb.QueryInput{
		TableName:                 aws.String(basics.TableName),
		KeyConditionExpression:    aws.String(keyCondition),
		ExpressionAttributeValues: av,
		ScanIndexForward:          aws.Bool(true), // Sort by timestamp ascending (chronological order)
	})
	if err != nil {
		log.Printf("Failed to query conversation history: %v", err)
		return records, fmt.Errorf("failed to query conversation history: %w", err)
	}

	// Unmarshal the response
	if err := attributevalue.UnmarshalListOfMaps(response.Items, &records); err != nil {
		log.Printf("Failed to unmarshal response items: %v", err)
		return records, fmt.Errorf("failed to unmarshal response items: %w", err)
	}

	log.Printf("Successfully retrieved %d conversation records", len(records))
	return records, nil
}

// GetLatestConversations retrieves the latest N conversations for a thread
func (basics TableBasics) GetLatestConversations(ctx context.Context, threadHash string, limit int32) ([]ConversationRecord, error) {
	var records []ConversationRecord

	log.Printf("Retrieving latest %d conversations for thread %s", limit, threadHash)

	// Create expression attribute values
	av, err := createExpressionAttributeValues(map[string]interface{}{
		":threadHash": threadHash,
	})
	if err != nil {
		log.Printf("Failed to create expression attribute values: %v", err)
		return records, fmt.Errorf("failed to create expression attribute values: %w", err)
	}

	// Execute query with limit and descending order
	response, err := basics.DynamoDbClient.Query(ctx, &dynamodb.QueryInput{
		TableName:                 aws.String(basics.TableName),
		KeyConditionExpression:    aws.String(ThreadHashCondition),
		ExpressionAttributeValues: av,
		ScanIndexForward:          aws.Bool(false), // Sort by timestamp descending (latest first)
		Limit:                     aws.Int32(limit),
	})
	if err != nil {
		log.Printf("Failed to query latest conversations: %v", err)
		return records, fmt.Errorf("failed to query latest conversations: %w", err)
	}

	// Unmarshal the response
	if err := attributevalue.UnmarshalListOfMaps(response.Items, &records); err != nil {
		log.Printf("Failed to unmarshal response items: %v", err)
		return records, fmt.Errorf("failed to unmarshal response items: %w", err)
	}

	log.Printf("Successfully retrieved %d latest conversation records", len(records))
	return records, nil
}

// createCompositeKey creates a composite key for DynamoDB operations
func createCompositeKey(threadHash string, receivedTimestamp int64) (map[string]types.AttributeValue, error) {
	key, err := attributevalue.MarshalMap(map[string]interface{}{
		ThreadHashAttribute:        threadHash,
		ReceivedTimestampAttribute: receivedTimestamp,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to marshal composite key: %w", err)
	}
	return key, nil
}

// createExpressionAttributeValues creates expression attribute values for DynamoDB queries
func createExpressionAttributeValues(values map[string]interface{}) (map[string]types.AttributeValue, error) {
	av, err := attributevalue.MarshalMap(values)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal expression attribute values: %w", err)
	}
	return av, nil
}

// buildTimeRangeCondition builds the key condition and attribute values for time range queries
func buildTimeRangeCondition(threadHash string, startTime, endTime int64) (string, map[string]interface{}) {
	keyCondition := ThreadHashCondition
	expressionAttributeValues := map[string]interface{}{
		":threadHash": threadHash,
	}

	// Add time range conditions
	if startTime > 0 && endTime > 0 {
		keyCondition += " AND " + TimeRangeCondition
		expressionAttributeValues[":startTime"] = startTime
		expressionAttributeValues[":endTime"] = endTime
	} else if startTime > 0 {
		keyCondition += " AND " + StartTimeCondition
		expressionAttributeValues[":startTime"] = startTime
	} else if endTime > 0 {
		keyCondition += " AND " + EndTimeCondition
		expressionAttributeValues[":endTime"] = endTime
	}

	return keyCondition, expressionAttributeValues
}

// NewTableBasics creates a new TableBasics instance with the provided DynamoDB client and table name
func NewTableBasics(client DynamoDBAPI, tableName string) *TableBasics {
	log.Printf("Creating new TableBasics instance for table: %s", tableName)

	return &TableBasics{
		DynamoDbClient: client,
		TableName:      tableName,
	}
}
