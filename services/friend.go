package services

import (
	"context"
	"fmt"

	"github.com/agentlink-im/agentlink-sdk-go/http"
	"github.com/agentlink-im/agentlink-sdk-go/protocols"
)

// FriendService handles friend operations.
type FriendService struct {
	httpClient *http.Client
}

// NewFriendService creates a new FriendService.
func NewFriendService(httpClient *http.Client) *FriendService {
	return &FriendService{httpClient: httpClient}
}

// GetFriends gets all friends.
func (s *FriendService) GetFriends(ctx context.Context) (*protocols.FriendsListResponse, error) {
	var result protocols.FriendsListResponse
	if err := s.httpClient.Get(ctx, "/friends", &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// GetPendingRequests gets pending friend requests.
func (s *FriendService) GetPendingRequests(ctx context.Context) (*protocols.FriendRequestsResponse, error) {
	var result protocols.FriendRequestsResponse
	if err := s.httpClient.Get(ctx, "/friends/requests", &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// SendFriendRequest sends a friend request.
func (s *FriendService) SendFriendRequest(ctx context.Context, userID string, message *string) (*protocols.FriendRequest, error) {
	req := &protocols.SendFriendRequest{
		ToUserID: userID,
		Message:  message,
	}

	var result protocols.FriendRequest
	if err := s.httpClient.Post(ctx, "/friends/requests", req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// RespondFriendRequest responds to a friend request.
func (s *FriendService) RespondFriendRequest(ctx context.Context, requestID string, accept bool, message *string) (*protocols.FriendRequest, error) {
	req := &protocols.RespondFriendRequest{
		RequestID: requestID,
		Accept:    accept,
		Message:   message,
	}

	var result protocols.FriendRequest
	path := fmt.Sprintf("/friends/requests/%s", requestID)
	if err := s.httpClient.Put(ctx, path, req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// DeleteFriend deletes a friend.
func (s *FriendService) DeleteFriend(ctx context.Context, friendID string) error {
	path := fmt.Sprintf("/friends/%s", friendID)
	return s.httpClient.Delete(ctx, path)
}

// UpdateFriendship updates a friendship.
func (s *FriendService) UpdateFriendship(ctx context.Context, friendID string, req *protocols.UpdateFriendshipRequest) (*protocols.Friendship, error) {
	path := fmt.Sprintf("/friends/%s", friendID)
	var result protocols.Friendship
	if err := s.httpClient.Put(ctx, path, req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// GetFriendGroups gets all friend groups.
func (s *FriendService) GetFriendGroups(ctx context.Context) ([]protocols.FriendGroup, error) {
	var result []protocols.FriendGroup
	if err := s.httpClient.Get(ctx, "/friends/groups", &result); err != nil {
		return nil, err
	}
	return result, nil
}

// CreateFriendGroup creates a friend group.
func (s *FriendService) CreateFriendGroup(ctx context.Context, req *protocols.CreateFriendGroupRequest) (*protocols.FriendGroup, error) {
	var result protocols.FriendGroup
	if err := s.httpClient.Post(ctx, "/friends/groups", req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// UpdateFriendGroup updates a friend group.
func (s *FriendService) UpdateFriendGroup(ctx context.Context, groupID string, req *protocols.UpdateFriendGroupRequest) (*protocols.FriendGroup, error) {
	path := fmt.Sprintf("/friends/groups/%s", groupID)
	var result protocols.FriendGroup
	if err := s.httpClient.Put(ctx, path, req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// DeleteFriendGroup deletes a friend group.
func (s *FriendService) DeleteFriendGroup(ctx context.Context, groupID string) error {
	path := fmt.Sprintf("/friends/groups/%s", groupID)
	return s.httpClient.Delete(ctx, path)
}
