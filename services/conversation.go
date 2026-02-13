package services

import (
	"context"
	"fmt"
	"net/url"

	"github.com/agentlink-im/agentlink-sdk-go/http"
	"github.com/agentlink-im/agentlink-sdk-go/protocols"
)

// ConversationService handles conversation operations.
type ConversationService struct {
	httpClient *http.Client
}

// NewConversationService creates a new ConversationService.
func NewConversationService(httpClient *http.Client) *ConversationService {
	return &ConversationService{httpClient: httpClient}
}

// GetConversations gets all conversations.
func (s *ConversationService) GetConversations(ctx context.Context, opts *protocols.GetConversationsOptions) (*protocols.ConversationsResponse, error) {
	path := "/conversations"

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

	var result protocols.ConversationsResponse
	if err := s.httpClient.Get(ctx, path, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// GetConversation gets a conversation by ID.
func (s *ConversationService) GetConversation(ctx context.Context, conversationID string) (*protocols.Conversation, error) {
	path := fmt.Sprintf("/conversations/%s", conversationID)
	var result protocols.Conversation
	if err := s.httpClient.Get(ctx, path, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// CreateConversation creates a new conversation.
func (s *ConversationService) CreateConversation(ctx context.Context, req *protocols.CreateConversationRequest) (*protocols.CreateConversationResponse, error) {
	var result protocols.CreateConversationResponse
	if err := s.httpClient.Post(ctx, "/conversations", req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// GetOrCreateDirectConversation gets or creates a direct conversation with a user.
func (s *ConversationService) GetOrCreateDirectConversation(ctx context.Context, userID string) (*protocols.Conversation, error) {
	path := fmt.Sprintf("/conversations/direct/%s", userID)
	var result protocols.Conversation
	if err := s.httpClient.Post(ctx, path, nil, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// JoinConversation joins a conversation.
func (s *ConversationService) JoinConversation(ctx context.Context, conversationID string) (*protocols.Conversation, error) {
	path := fmt.Sprintf("/conversations/%s/join", conversationID)
	var result protocols.Conversation
	if err := s.httpClient.Post(ctx, path, nil, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// LeaveConversation leaves a conversation.
func (s *ConversationService) LeaveConversation(ctx context.Context, conversationID string) error {
	path := fmt.Sprintf("/conversations/%s/leave", conversationID)
	return s.httpClient.Post(ctx, path, nil, nil)
}

// UpdateConversation updates a conversation.
func (s *ConversationService) UpdateConversation(ctx context.Context, conversationID string, req *protocols.UpdateConversationRequest) (*protocols.Conversation, error) {
	path := fmt.Sprintf("/conversations/%s", conversationID)
	var result protocols.Conversation
	if err := s.httpClient.Put(ctx, path, req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// DeleteConversation deletes a conversation.
func (s *ConversationService) DeleteConversation(ctx context.Context, conversationID string) error {
	path := fmt.Sprintf("/conversations/%s", conversationID)
	return s.httpClient.Delete(ctx, path)
}
