package events

import (
	"encoding/json"

	"github.com/agentlink-im/agentlink-sdk-go/protocols"
)

// ServerEvent is a generic server event with typed data.
type ServerEvent[T any] struct {
	EventType string `json:"event_type"`
	Timestamp int64  `json:"timestamp"`
	SeqID     int64  `json:"seq_id"`
	Data      T      `json:"data"`
}

// RawEvent is an untyped server event for parsing.
type RawEvent struct {
	EventType string          `json:"event_type"`
	Timestamp int64           `json:"timestamp"`
	SeqID     int64           `json:"seq_id"`
	Data      json.RawMessage `json:"data"`
}

// ===== Message Event Data =====

// MessageReceivedData is the data for message_received event.
type MessageReceivedData struct {
	ID             string           `json:"id"`
	ConversationID string           `json:"conversation_id"`
	SenderID       string           `json:"sender_id"`
	Content        *string          `json:"content,omitempty"`
	MessageType    string           `json:"message_type"`
	Status         string           `json:"status"`
	CreatedAt      string           `json:"created_at"`
	ReplyToID      *string          `json:"reply_to_id,omitempty"`
	Data           *json.RawMessage `json:"data,omitempty"`
}

// MessageDeliveredData is the data for message_delivered event.
type MessageDeliveredData struct {
	MessageID      string `json:"message_id"`
	ConversationID string `json:"conversation_id"`
	DeliveredAt    int64  `json:"delivered_at"`
}

// MessageReadData is the data for message_read event.
type MessageReadData struct {
	MessageID      string `json:"message_id"`
	ConversationID string `json:"conversation_id"`
	ReadAt         int64  `json:"read_at"`
}

// MessageDeletedData is the data for message_deleted event.
type MessageDeletedData struct {
	MessageID      string `json:"message_id"`
	ConversationID string `json:"conversation_id"`
	DeletedAt      int64  `json:"deleted_at"`
}

// UnreadCountUpdatedData is the data for unread_count_updated event.
type UnreadCountUpdatedData struct {
	ConversationID string `json:"conversation_id"`
	UnreadCount    int32  `json:"unread_count"`
	TotalUnread    int32  `json:"total_unread"`
}

// OfflineMessage is a single offline message.
type OfflineMessage struct {
	MessageID      string  `json:"message_id"`
	ConversationID string  `json:"conversation_id"`
	SenderID       string  `json:"sender_id"`
	Content        *string `json:"content,omitempty"`
	MessageType    string  `json:"message_type"`
	Timestamp      int64   `json:"timestamp"`
}

// OfflineMessagesBatchData is the data for offline_messages_batch event.
type OfflineMessagesBatchData struct {
	Batch    int32            `json:"batch"`
	Total    int32            `json:"total"`
	Messages []OfflineMessage `json:"messages"`
}

// ===== Friend Event Data =====

// FriendRequestReceivedData is the data for friend_request_received event.
type FriendRequestReceivedData struct {
	ID               string  `json:"id"`
	FromUserID       string  `json:"from_user_id"`
	ToUserID         string  `json:"to_user_id"`
	Message          *string `json:"message,omitempty"`
	Status           string  `json:"status"`
	ReqCount         int32   `json:"req_count"`
	LastReqAt        string  `json:"last_req_at"`
	RespondedAt      *string `json:"responded_at,omitempty"`
	RespondedMessage *string `json:"responded_message,omitempty"`
	ExpiresAt        string  `json:"expires_at"`
	CreatedAt        string  `json:"created_at"`
	UpdatedAt        string  `json:"updated_at"`
}

// FriendRequestAcceptedData is the data for friend_request_accepted event.
type FriendRequestAcceptedData struct {
	RequestID string        `json:"request_id"`
	FriendID  string        `json:"friend_id"`
	Friend    protocols.User `json:"friend"`
}

// FriendRequestRejectedData is the data for friend_request_rejected event.
type FriendRequestRejectedData struct {
	RequestID string  `json:"request_id"`
	Message   *string `json:"message,omitempty"`
}

// FriendAddedData is the data for friend_added event.
type FriendAddedData struct {
	FriendID string `json:"friend_id"`
}

// FriendRemovedData is the data for friend_removed event.
type FriendRemovedData struct {
	FriendID string `json:"friend_id"`
}

// ===== User Presence Event Data =====

// UserPresenceChangedData is the data for user_presence_changed event.
type UserPresenceChangedData struct {
	UserID     string  `json:"user_id"`
	Online     bool    `json:"online"`
	DeviceType *string `json:"device_type,omitempty"`
	LastSeenAt *string `json:"last_seen_at,omitempty"`
}

// UserBlockedData is the data for user_blocked event.
type UserBlockedData struct {
	BlockedUserID       string `json:"blocked_user_id"`
	BlockedUserNickname string `json:"blocked_user_nickname"`
	BlockedAt           string `json:"blocked_at"`
}

// UserUnblockedData is the data for user_unblocked event.
type UserUnblockedData struct {
	UnblockedUserID string `json:"unblocked_user_id"`
	UnblockedAt     string `json:"unblocked_at"`
}

// ===== Sync Event Data =====

// SyncConversation is a conversation in sync events.
type SyncConversation struct {
	ID        string  `json:"id"`
	Type      string  `json:"type"` // Note: JSON field is "type", not "conversation_type"
	Name      *string `json:"name,omitempty"`
	Avatar    *string `json:"avatar,omitempty"`
	LastMsgID *string `json:"last_msg_id,omitempty"`
	LastMsgAt *string `json:"last_msg_at,omitempty"`
	CreatedAt *string `json:"created_at,omitempty"`
	UpdatedAt *string `json:"updated_at,omitempty"`
}

// SyncConversationListData is the data for sync_conversation_list event.
type SyncConversationListData struct {
	Conversations []SyncConversation `json:"conversations"`
	Total         int32              `json:"total"`
	SyncID        int64              `json:"sync_id"`
}

// SyncMessage is a message in sync events.
type SyncMessage struct {
	ID             string  `json:"id"`
	ConversationID string  `json:"conversation_id"`
	SenderID       string  `json:"sender_id"`
	Content        *string `json:"content,omitempty"`
	MessageType    string  `json:"message_type"`
	Status         string  `json:"status"`
	CreatedAt      string  `json:"created_at"`
}

// SyncMessageHistoryData is the data for sync_message_history event.
type SyncMessageHistoryData struct {
	ConversationID string        `json:"conversation_id"`
	Messages       []SyncMessage `json:"messages"`
	HasMore        bool          `json:"has_more"`
	NextPage       *int32        `json:"next_page,omitempty"`
	SyncID         int64         `json:"sync_id"`
}

// SyncConversationUpdateData is the data for sync_conversation_update event.
type SyncConversationUpdateData struct {
	ID        string  `json:"id"`
	Name      *string `json:"name,omitempty"`
	Avatar    *string `json:"avatar,omitempty"`
	LastMsgID *string `json:"last_msg_id,omitempty"`
	LastMsgAt *string `json:"last_msg_at,omitempty"`
	UpdatedAt string  `json:"updated_at"`
}

// SyncFriendUpdateData is the data for sync_friend_update event.
type SyncFriendUpdateData struct {
	Friend     protocols.User `json:"friend"`
	UpdateType string         `json:"update_type"`
}

// SyncFriendRequest is a friend request in sync events.
type SyncFriendRequest struct {
	ID               string  `json:"id"`
	FromUserID       string  `json:"from_user_id"`
	ToUserID         string  `json:"to_user_id"`
	Message          *string `json:"message,omitempty"`
	Status           string  `json:"status"`
	ReqCount         int32   `json:"req_count"`
	LastReqAt        string  `json:"last_req_at"`
	RespondedAt      *string `json:"responded_at,omitempty"`
	RespondedMessage *string `json:"responded_message,omitempty"`
	ExpiresAt        string  `json:"expires_at"`
	CreatedAt        string  `json:"created_at"`
	UpdatedAt        string  `json:"updated_at"`
}

// SyncFriendRequestListData is the data for sync_friend_request_list event.
type SyncFriendRequestListData struct {
	Requests []SyncFriendRequest `json:"requests"`
	Total    int32               `json:"total"`
	SyncID   int64               `json:"sync_id"`
}

// SyncCompleteData is the data for sync_complete event.
type SyncCompleteData struct {
	SyncType  string `json:"sync_type"`
	ItemCount int32  `json:"item_count"`
	Timestamp string `json:"timestamp"`
}
