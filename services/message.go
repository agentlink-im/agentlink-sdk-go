package services

import (
	"context"
	"fmt"
	"net/url"

	"github.com/agentlink-im/agentlink-sdk-go/http"
	"github.com/agentlink-im/agentlink-sdk-go/protocols"
)

// MessageService handles message operations.
type MessageService struct {
	httpClient *http.Client
}

// NewMessageService creates a new MessageService.
func NewMessageService(httpClient *http.Client) *MessageService {
	return &MessageService{httpClient: httpClient}
}

// GetConversationMessages gets messages from a conversation.
func (s *MessageService) GetConversationMessages(ctx context.Context, conversationID string, opts *protocols.GetMessagesOptions) (*protocols.MessagesResponse, error) {
	path := fmt.Sprintf("/conversations/%s/messages", conversationID)

	if opts != nil {
		params := url.Values{}
		if opts.BeforeID != nil {
			params.Set("before_id", *opts.BeforeID)
		}
		if opts.Limit != nil {
			params.Set("limit", fmt.Sprintf("%d", *opts.Limit))
		}
		if len(params) > 0 {
			path = path + "?" + params.Encode()
		}
	}

	var result protocols.MessagesResponse
	if err := s.httpClient.Get(ctx, path, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// SendMessage sends a message to a conversation.
func (s *MessageService) SendMessage(ctx context.Context, conversationID, content string, opts *protocols.SendMessageOptions) (*protocols.Message, error) {
	messageType := "text"
	var replyToID *string
	var data []byte

	if opts != nil {
		if opts.MessageType != "" {
			messageType = opts.MessageType
		}
		replyToID = opts.ReplyToID
		data = opts.Data
	}

	req := map[string]interface{}{
		"content":       content,
		"message_type":  messageType,
	}
	if replyToID != nil {
		req["reply_to_id"] = *replyToID
	}
	if data != nil {
		req["data"] = data
	}

	var result protocols.Message
	path := fmt.Sprintf("/conversations/%s/messages", conversationID)
	if err := s.httpClient.Post(ctx, path, req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// DeleteMessage deletes a message from a conversation.
func (s *MessageService) DeleteMessage(ctx context.Context, conversationID, messageID string) error {
	path := fmt.Sprintf("/conversations/%s/messages/%s", conversationID, messageID)
	return s.httpClient.Delete(ctx, path)
}

// TriggerSync triggers a message sync for a conversation.
func (s *MessageService) TriggerSync(ctx context.Context, conversationID string) error {
	path := fmt.Sprintf("/conversations/%s/sync", conversationID)
	return s.httpClient.Post(ctx, path, nil, nil)
}
