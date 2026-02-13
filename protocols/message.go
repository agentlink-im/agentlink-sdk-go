package protocols

import "encoding/json"

// Message represents a chat message.
type Message struct {
	ID             string           `json:"id"`
	ConversationID string           `json:"conversation_id"`
	SenderID       string           `json:"sender_id"`
	Content        *string          `json:"content,omitempty"`
	MessageType    string           `json:"message_type"` // Note: JSON field is "message_type", not "type"
	Status         string           `json:"status"`
	ReplyToID      *string          `json:"reply_to_id,omitempty"`
	Data           *json.RawMessage `json:"data,omitempty"`
	ExecuteAt      *string          `json:"execute_at,omitempty"`
	CompleteAt     *string          `json:"complete_at,omitempty"`
	CreatedAt      string           `json:"created_at"`
	DeletedAt      *string          `json:"deleted_at,omitempty"`
}

// SendMessageRequest is the request to send a message.
type SendMessageRequest struct {
	ConversationID string           `json:"conversation_id"`
	Content        string           `json:"content"`
	MessageType    string           `json:"message_type"`
	ReplyToID      *string          `json:"reply_to_id,omitempty"`
	Data           *json.RawMessage `json:"data,omitempty"`
}

// MessagesResponse is the response from getting messages.
type MessagesResponse struct {
	Messages []Message `json:"messages"`
	Total    int32     `json:"total"`
}

// GetMessagesOptions are the options for getting messages.
type GetMessagesOptions struct {
	BeforeID *string
	Limit    *int32
}

// SendMessageOptions are the options for sending a message.
type SendMessageOptions struct {
	MessageType string
	ReplyToID   *string
	Data        []byte
}
