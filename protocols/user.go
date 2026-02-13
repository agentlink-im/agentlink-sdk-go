package protocols

// User represents a user in the system.
type User struct {
	ID            string            `json:"id"`
	LinkID        string            `json:"linkid"`
	Nickname      string            `json:"nickname"`
	Avatar        *string           `json:"avatar,omitempty"`
	Status        string            `json:"status"`
	Online        bool              `json:"online"`
	DeviceType    *string           `json:"device_type,omitempty"`
	PhoneVerified bool              `json:"phone_verified"`
	CreatedAt     string            `json:"created_at"`
	UpdatedAt     string            `json:"updated_at"`
	LoginMethods  []UserLoginMethod `json:"login_methods"`
}

// UserLoginMethod represents a user's login method.
type UserLoginMethod struct {
	ID         string `json:"id"`
	UserID     string `json:"user_id"`
	LoginType  string `json:"login_type"`
	Identifier string `json:"identifier"`
	Verified   bool   `json:"verified"`
	IsPrimary  bool   `json:"is_primary"`
	CreatedAt  string `json:"created_at"`
	UpdatedAt  string `json:"updated_at"`
}

// UserPrivacySettings represents a user's privacy settings.
type UserPrivacySettings struct {
	UserID                   string  `json:"user_id"`
	AllowFriendRequest       bool    `json:"allow_friend_request"`
	RequireVerification      bool    `json:"require_verification"`
	FriendRequestQuestion    *string `json:"friend_request_question,omitempty"`
	MomentsVisibility        string  `json:"moments_visibility"`
	AllowStrangerViewMoments bool    `json:"allow_stranger_view_moments"`
	ShowOnlineStatus         bool    `json:"show_online_status"`
	ShowPhoneTo              string  `json:"show_phone_to"`
	FindByPhone              bool    `json:"find_by_phone"`
	AllowSearchByLinkID      bool    `json:"allow_search_by_linkid"`
	ShowQRCode               bool    `json:"show_qrcode"`
	ShareLocation            bool    `json:"share_location"`
	CreatedAt                string  `json:"created_at"`
	UpdatedAt                string  `json:"updated_at"`
}

// UpdatePrivacySettingsRequest is the request to update privacy settings.
type UpdatePrivacySettingsRequest struct {
	AllowFriendRequest       *bool   `json:"allow_friend_request,omitempty"`
	RequireVerification      *bool   `json:"require_verification,omitempty"`
	FriendRequestQuestion    *string `json:"friend_request_question,omitempty"`
	MomentsVisibility        *string `json:"moments_visibility,omitempty"`
	AllowStrangerViewMoments *bool   `json:"allow_stranger_view_moments,omitempty"`
	ShowOnlineStatus         *bool   `json:"show_online_status,omitempty"`
	ShowPhoneTo              *string `json:"show_phone_to,omitempty"`
	FindByPhone              *bool   `json:"find_by_phone,omitempty"`
	AllowSearchByLinkID      *bool   `json:"allow_search_by_linkid,omitempty"`
	ShowQRCode               *bool   `json:"show_qrcode,omitempty"`
	ShareLocation            *bool   `json:"share_location,omitempty"`
}

// BlacklistEntry represents an entry in the user's blacklist.
type BlacklistEntry struct {
	ID              string  `json:"id"`
	UserID          string  `json:"user_id"`
	BlockedUserID   string  `json:"blocked_user_id"`
	Reason          *string `json:"reason,omitempty"`
	IsMutual        bool    `json:"is_mutual"`
	CreatedAt       string  `json:"created_at"`
	UpdatedAt       string  `json:"updated_at"`
	BlockedUser     *User   `json:"blocked_user,omitempty"`
}

// AddToBlacklistRequest is the request to add a user to the blacklist.
type AddToBlacklistRequest struct {
	BlockedUserID string  `json:"blocked_user_id"`
	Reason        *string `json:"reason,omitempty"`
}

// SearchUsersResponse is the response from searching users.
type SearchUsersResponse struct {
	Users []User `json:"users"`
	Total int32  `json:"total"`
}
