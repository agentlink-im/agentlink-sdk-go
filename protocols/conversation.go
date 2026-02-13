package protocols

// Conversation represents a chat conversation.
type Conversation struct {
	ID           string                `json:"id"`
	Type         string                `json:"type"` // Note: JSON field is "type", not "conversation_type"
	Name         *string               `json:"name,omitempty"`
	Avatar       *string               `json:"avatar,omitempty"`
	Description  *string               `json:"description,omitempty"`
	MaxMembers   *int32                `json:"max_members,omitempty"`
	CreatedByID  *string               `json:"created_by_id,omitempty"`
	LastMsgAt    *string               `json:"last_msg_at,omitempty"`
	LastMsgID    *string               `json:"last_msg_id,omitempty"`
	CreatedAt    string                `json:"created_at"`
	UpdatedAt    string                `json:"updated_at"`
	DeletedAt    *string               `json:"deleted_at,omitempty"`
	Messages     *[]Message            `json:"messages,omitempty"`
	LastMessage  *Message              `json:"last_message,omitempty"`
	Members      *[]ConversationMember `json:"members,omitempty"`
}

// ConversationMember represents a member in a conversation.
type ConversationMember struct {
	ID             string  `json:"id"`
	ConversationID string  `json:"conversation_id"`
	UserID         string  `json:"user_id"`
	Role           string  `json:"role"`
	JoinedAt       string  `json:"joined_at"`
	LastReadAt     *string `json:"last_read_at,omitempty"`
	UnreadCount    int32   `json:"unread_count"`
	IsMuted        bool    `json:"is_muted"`
	CreatedAt      string  `json:"created_at"`
	UpdatedAt      string  `json:"updated_at"`
}

// CreateConversationRequest is the request to create a conversation.
type CreateConversationRequest struct {
	Type      string   `json:"type"` // "direct" or "group"
	MemberIDs []string `json:"member_ids"`
	Name      *string  `json:"name,omitempty"` // Required for groups
}

// CreateConversationResponse is the response from creating a conversation.
type CreateConversationResponse struct {
	ConversationID string `json:"conversation_id"`
}

// ConversationsResponse is the response from getting conversations.
type ConversationsResponse struct {
	Conversations []Conversation `json:"conversations"`
	Total         int32          `json:"total"`
}

// GetConversationsOptions are the options for getting conversations.
type GetConversationsOptions struct {
	Limit    *int32
	BeforeID *string
}

// UpdateConversationRequest is the request to update a conversation.
type UpdateConversationRequest struct {
	Name        *string `json:"name,omitempty"`
	Avatar      *string `json:"avatar,omitempty"`
	Description *string `json:"description,omitempty"`
}
