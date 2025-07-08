package main

type SlackEvent struct {
	Type    string `json:"type"`
	Subtype string `json:"subtype,omitempty"`
	Text    string `json:"text"`
	User    string `json:"user"`
}

type SlackPayload struct {
	Event SlackEvent `json:"event"`
}

type Event struct {
	Type      string `json:"type"`
	Channel   string `json:"channel"`
	User      string `json:"user"`
	Text      string `json:"text"`
	Timestamp string `json:"ts"`
	Subtype   string `json:"subtype,omitempty"`
	BotId     string `json:"bot_id,omitempty"`
	AppId     string `json:"app_id,omitempty"`
}

type SlackRawInput struct {
	Type      string `json:"type"`                // URL verification type
	Token     string `json:"token,omitempty"`     // Slack token
	Challenge string `json:"challenge,omitempty"` // URL verification challenge
	Event     Event  `json:"event"`               // Slack event data
}

type ConversationRecord struct {
	ThreadHash      string `json:"thread_hash" dynamodb:"thread_hash"`           // Partition Key (ChannelID + ThreadID のハッシュ)
	ReceivedAt      int64  `json:"received_at" dynamodb:"received_at"`           // Sort Key (メッセージ受信時間)
	ChannelID       string `json:"channel_id" dynamodb:"channel_id"`             // GSI用
	ThreadTimestamp string `json:"thread_timestamp" dynamodb:"thread_timestamp"` // GSI用
	UserMessage     string `json:"user_message" dynamodb:"user_message"`         // ユーザーのプロンプト
	Conclusion      string `json:"conclusion" dynamodb:"conclusion"`             // AI回答
}

type AgentInput struct {
	ConversationRecord ConversationRecord `json:"conversation_record"`
	PromptHistory      []History          `json:"prompt_history"`
}

type AgentOutput struct {
	ConversationRecord ConversationRecord `json:"conversation_record"`
	Response           string             `json:"response"`
}

type History struct {
	UserMessage string `json:"user_message"`
	Response    string `json:"response"`
}
