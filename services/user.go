package services

import (
	"context"
	"fmt"

	"github.com/agentlink-im/agentlink-sdk-go/http"
	"github.com/agentlink-im/agentlink-sdk-go/protocols"
)

// UserService handles user operations.
type UserService struct {
	httpClient *http.Client
}

// NewUserService creates a new UserService.
func NewUserService(httpClient *http.Client) *UserService {
	return &UserService{httpClient: httpClient}
}

// GetMe gets the current user's profile.
func (s *UserService) GetMe(ctx context.Context) (*protocols.User, error) {
	var result protocols.User
	if err := s.httpClient.Get(ctx, "/users/me", &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// SearchUsers searches for users by query.
func (s *UserService) SearchUsers(ctx context.Context, query string, limit int) (*protocols.SearchUsersResponse, error) {
	var result protocols.SearchUsersResponse
	path := fmt.Sprintf("/users/search?q=%s&limit=%d", query, limit)
	if err := s.httpClient.Get(ctx, path, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// GetPrivacySettings gets the user's privacy settings.
func (s *UserService) GetPrivacySettings(ctx context.Context) (*protocols.UserPrivacySettings, error) {
	var result protocols.UserPrivacySettings
	if err := s.httpClient.Get(ctx, "/users/me/privacy", &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// UpdatePrivacySettings updates the user's privacy settings.
func (s *UserService) UpdatePrivacySettings(ctx context.Context, req *protocols.UpdatePrivacySettingsRequest) (*protocols.UserPrivacySettings, error) {
	var result protocols.UserPrivacySettings
	if err := s.httpClient.Put(ctx, "/users/me/privacy", req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// GetBlacklist gets the user's blacklist.
func (s *UserService) GetBlacklist(ctx context.Context) ([]protocols.BlacklistEntry, error) {
	var result []protocols.BlacklistEntry
	if err := s.httpClient.Get(ctx, "/users/me/blacklist", &result); err != nil {
		return nil, err
	}
	return result, nil
}

// AddToBlacklist adds a user to the blacklist.
func (s *UserService) AddToBlacklist(ctx context.Context, req *protocols.AddToBlacklistRequest) (*protocols.BlacklistEntry, error) {
	var result protocols.BlacklistEntry
	if err := s.httpClient.Post(ctx, "/users/me/blacklist", req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// RemoveFromBlacklist removes a user from the blacklist.
func (s *UserService) RemoveFromBlacklist(ctx context.Context, userID string) error {
	path := fmt.Sprintf("/users/me/blacklist/%s", userID)
	return s.httpClient.Delete(ctx, path)
}
