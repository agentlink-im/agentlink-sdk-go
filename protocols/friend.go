package protocols

import "encoding/json"

// Friendship represents a friendship relationship.
type Friendship struct {
	ID             string           `json:"id"`
	UserID         string           `json:"user_id"`
	FriendID       string           `json:"friend_id"`
	Remark         *string          `json:"remark,omitempty"`
	GroupID        *string          `json:"group_id,omitempty"`
	IsFavorite     bool             `json:"is_favorite"`
	Tags           *json.RawMessage `json:"tags,omitempty"`
	CanViewMoments *bool            `json:"can_view_moments,omitempty"`
	CanViewAlbum   *bool            `json:"can_view_album,omitempty"`
	FriendSince    string           `json:"friend_since"`
	CreatedAt      string           `json:"created_at"`
	UpdatedAt      string           `json:"updated_at"`
	Friend         *User            `json:"friend,omitempty"`
	Group          *FriendGroupInfo `json:"group,omitempty"`
}

// FriendGroupInfo contains basic info about a friend group.
type FriendGroupInfo struct {
	ID   *string `json:"id,omitempty"`
	Name *string `json:"name,omitempty"`
}

// FriendGroup represents a group for organizing friends.
type FriendGroup struct {
	ID          string  `json:"id"`
	UserID      string  `json:"user_id"`
	Name        string  `json:"name"`
	Color       *string `json:"color,omitempty"`
	Icon        *string `json:"icon,omitempty"`
	SortOrder   int32   `json:"sort_order"`
	CreatedAt   string  `json:"created_at"`
	UpdatedAt   string  `json:"updated_at"`
	MemberCount *int32  `json:"member_count,omitempty"`
}

// FriendRequest represents a friend request.
type FriendRequest struct {
	ID               string  `json:"id"`
	FromUserID       string  `json:"from_user_id"`
	ToUserID         string  `json:"to_user_id"`
	Status           string  `json:"status"` // pending, accepted, rejected, expired
	Message          *string `json:"message,omitempty"`
	ReqCount         int32   `json:"req_count"`
	LastReqAt        string  `json:"last_req_at"`
	RespondedAt      *string `json:"responded_at,omitempty"`
	RespondedMessage *string `json:"responded_message,omitempty"`
	ExpiresAt        string  `json:"expires_at"`
	CreatedAt        string  `json:"created_at"`
	UpdatedAt        string  `json:"updated_at"`
}

// FriendsListResponse is the response from getting friends.
type FriendsListResponse struct {
	Total   int32       `json:"total"`
	Friends []Friendship `json:"friends"`
}

// FriendRequestsResponse is the response from getting friend requests.
type FriendRequestsResponse struct {
	Pending  int32          `json:"pending"`
	Requests []FriendRequest `json:"requests"`
}

// SendFriendRequest is the request to send a friend request.
type SendFriendRequest struct {
	ToUserID string  `json:"to_user_id"`
	Message  *string `json:"message,omitempty"`
}

// RespondFriendRequest is the request to respond to a friend request.
type RespondFriendRequest struct {
	RequestID string  `json:"request_id"`
	Accept    bool    `json:"accept"`
	Message   *string `json:"message,omitempty"`
}

// CreateFriendGroupRequest is the request to create a friend group.
type CreateFriendGroupRequest struct {
	Name      string  `json:"name"`
	Color     *string `json:"color,omitempty"`
	Icon      *string `json:"icon,omitempty"`
	SortOrder *int32  `json:"sort_order,omitempty"`
}

// UpdateFriendGroupRequest is the request to update a friend group.
type UpdateFriendGroupRequest struct {
	Name      *string `json:"name,omitempty"`
	Color     *string `json:"color,omitempty"`
	Icon      *string `json:"icon,omitempty"`
	SortOrder *int32  `json:"sort_order,omitempty"`
}

// UpdateFriendshipRequest is the request to update a friendship.
type UpdateFriendshipRequest struct {
	Remark         *string    `json:"remark,omitempty"`
	GroupID        *string    `json:"group_id,omitempty"`
	IsFavorite     *bool      `json:"is_favorite,omitempty"`
	Tags           []string   `json:"tags,omitempty"`
	CanViewMoments *bool      `json:"can_view_moments,omitempty"`
	CanViewAlbum   *bool      `json:"can_view_album,omitempty"`
}

// SyncFriendListData is the data for sync_friend_list event.
type SyncFriendListData struct {
	Friends []Friendship  `json:"friends"`
	Groups  []FriendGroup `json:"groups"`
}
