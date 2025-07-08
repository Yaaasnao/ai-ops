package main

import (
	"encoding/json"
	"log"
	"strings"
)

// extractCleanMessage extracts clean text from AI agent response
// Handles various formats including JSON and Python dict string representations
func extractCleanMessage(message string) string {
	log.Printf("=== Extracting clean message ===")
	log.Printf("Original message: %s", message)

	// Try to parse as JSON first
	if cleanText := tryExtractFromJSON(message); cleanText != "" {
		log.Printf("Successfully extracted from JSON format")
		return cleanText
	}

	log.Printf("Not JSON or extraction failed, attempting Python dict parsing")

	// Try to extract from Python dict format
	if cleanText := tryExtractFromPythonDict(message); cleanText != "" {
		log.Printf("Successfully extracted from Python dict format")
		return cleanText
	}

	// If all else fails, clean up the original message
	cleanText := fallbackCleanup(message)
	log.Printf("Final clean text (preserving line breaks): %s", cleanText)
	return cleanText
}

// tryExtractFromJSON attempts to extract content from JSON format
func tryExtractFromJSON(message string) string {
	var responseData map[string]interface{}
	if err := json.Unmarshal([]byte(message), &responseData); err != nil {
		return ""
	}

	log.Printf("Message is JSON format, attempting to extract content")

	// Try to extract from content array structure
	if content, ok := responseData["content"].([]interface{}); ok && len(content) > 0 {
		if textObj, ok := content[0].(map[string]interface{}); ok {
			if text, ok := textObj["text"].(string); ok {
				cleanText := strings.TrimSpace(text)
				log.Printf("Extracted text from JSON: %s", cleanText)
				return cleanText
			}
		}
	}

	// If direct extraction failed, try to get any string value
	for key, value := range responseData {
		if str, ok := value.(string); ok && str != "" {
			log.Printf("Using value from key '%s' as fallback", key)
			return strings.TrimSpace(str)
		}
	}

	return ""
}

// tryExtractFromPythonDict attempts to extract content from Python dict string format
func tryExtractFromPythonDict(message string) string {
	if !strings.Contains(message, "'text': '") {
		return ""
	}

	// Find the start of the actual text content
	textStart := strings.Index(message, "'text': '")
	if textStart == -1 {
		return ""
	}

	// Move past the "'text': '" part
	textStart += len("'text': '")
	remaining := message[textStart:]

	// Look for the end of the text content (look for the closing pattern)
	textEnd := -1
	for _, endPattern := range []string{"'}]}", "'}", "\"}"} {
		if pos := strings.Index(remaining, endPattern); pos != -1 {
			if textEnd == -1 || pos < textEnd {
				textEnd = pos
			}
		}
	}

	if textEnd == -1 {
		return ""
	}

	extractedText := remaining[:textEnd]

	// Clean up escape sequences while preserving line breaks
	extractedText = cleanupEscapeSequences(extractedText)
	extractedText = strings.TrimSpace(extractedText)

	log.Printf("Extracted from Python dict format: %s", extractedText)
	return extractedText
}

// fallbackCleanup performs general cleanup when specific parsing fails
func fallbackCleanup(message string) string {
	cleanText := message

	// Remove common AI response prefixes and suffixes
	cleanText = strings.TrimPrefix(cleanText, "{'role': 'assistant', 'content': [{'text': '")
	cleanText = strings.TrimSuffix(cleanText, "'}]}")

	// Handle various quote patterns that might wrap the content
	if strings.HasPrefix(cleanText, "'") && strings.HasSuffix(cleanText, "'") {
		cleanText = strings.TrimPrefix(cleanText, "'")
		cleanText = strings.TrimSuffix(cleanText, "'")
	}

	// Clean up escape sequences while preserving line breaks
	cleanText = cleanupEscapeSequences(cleanText)

	// Remove excessive newlines (more than 3 consecutive) but keep reasonable spacing
	cleanText = normalizeNewlines(cleanText)

	// Final trim but preserve internal formatting
	return strings.TrimSpace(cleanText)
}

// cleanupEscapeSequences handles common escape sequences while preserving formatting
func cleanupEscapeSequences(text string) string {
	// Replace escape sequences with actual characters
	text = strings.ReplaceAll(text, "\\n", "\n")
	text = strings.ReplaceAll(text, "\\'", "'")
	text = strings.ReplaceAll(text, "\\\"", "\"")
	text = strings.ReplaceAll(text, "\\\\", "\\")
	return text
}

// normalizeNewlines reduces excessive consecutive newlines while preserving formatting
func normalizeNewlines(text string) string {
	// Remove excessive newlines (more than 3 consecutive) but keep reasonable spacing
	for strings.Contains(text, "\n\n\n\n") {
		text = strings.ReplaceAll(text, "\n\n\n\n", "\n\n\n")
	}
	return text
}
