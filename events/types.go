package events

// Event type constants.
const (
	// Message events
	EventMessageReceived      = "message_received"
	EventMessageDelivered     = "message_delivered"
	EventMessageRead          = "message_read"
	EventMessageDeleted       = "message_deleted"
	EventUnreadCountUpdated   = "unread_count_updated"
	EventOfflineMessagesBatch = "offline_messages_batch"

	// Friend events
	EventFriendRequestReceived = "friend_request_received"
	EventFriendRequestAccepted = "friend_request_accepted"
	EventFriendRequestRejected = "friend_request_rejected"
	EventFriendAdded           = "friend_added"
	EventFriendRemoved         = "friend_removed"

	// User presence events
	EventUserPresenceChanged = "user_presence_changed"
	EventUserBlocked         = "user_blocked"
	EventUserUnblocked       = "user_unblocked"

	// Sync events
	EventSyncConversationList   = "sync_conversation_list"
	EventSyncFriendList         = "sync_friend_list"
	EventSyncMessageHistory     = "sync_message_history"
	EventSyncConversationUpdate = "sync_conversation_update"
	EventSyncFriendUpdate       = "sync_friend_update"
	EventSyncFriendRequestList  = "sync_friend_request_list"
	EventSyncComplete           = "sync_complete"
)

// AllEvents returns a list of all event types.
var AllEvents = []string{
	EventMessageReceived,
	EventMessageDelivered,
	EventMessageRead,
	EventMessageDeleted,
	EventUnreadCountUpdated,
	EventOfflineMessagesBatch,
	EventFriendRequestReceived,
	EventFriendRequestAccepted,
	EventFriendRequestRejected,
	EventFriendAdded,
	EventFriendRemoved,
	EventUserPresenceChanged,
	EventUserBlocked,
	EventUserUnblocked,
	EventSyncConversationList,
	EventSyncFriendList,
	EventSyncMessageHistory,
	EventSyncConversationUpdate,
	EventSyncFriendUpdate,
	EventSyncFriendRequestList,
	EventSyncComplete,
}
