package services

import (
	"context"
	"fmt"

	sdkerrors "github.com/agentlink-im/agentlink-sdk-go/errors"
	"github.com/agentlink-im/agentlink-sdk-go/http"
	"github.com/agentlink-im/agentlink-sdk-go/protocols"
)

// AuthService handles authentication operations.
type AuthService struct {
	httpClient *http.Client
}

// NewAuthService creates a new AuthService.
func NewAuthService(httpClient *http.Client) *AuthService {
	return &AuthService{httpClient: httpClient}
}

// SendVerificationCode sends a verification code to an email address.
func (s *AuthService) SendVerificationCode(ctx context.Context, email string) (*protocols.SendCodeResponse, error) {
	req := &protocols.SendCodeRequest{
		CodeType: "email",
		Target:   email,
	}

	var result protocols.SendCodeResponse
	if err := s.httpClient.Post(ctx, "/auth/send-code", req, &result); err != nil {
		return nil, err
	}

	return &result, nil
}

// LoginWithEmailCode logs in with an email and verification code.
func (s *AuthService) LoginWithEmailCode(ctx context.Context, email, code string) (*protocols.LoginResponse, error) {
	req := &protocols.LoginRequest{
		Identifier: email,
		Code:       code,
	}

	var result protocols.LoginResponse
	if err := s.httpClient.Post(ctx, "/auth/login", req, &result); err != nil {
		return nil, err
	}

	return &result, nil
}

// CheckLinkID checks if a LinkID is available.
func (s *AuthService) CheckLinkID(ctx context.Context, linkID string) (*protocols.CheckLinkIDResponse, error) {
	var result protocols.CheckLinkIDResponse
	path := fmt.Sprintf("/auth/check-linkid?linkid=%s", linkID)
	if err := s.httpClient.Get(ctx, path, &result); err != nil {
		return nil, err
	}

	return &result, nil
}

// SetLinkID sets the user's LinkID.
func (s *AuthService) SetLinkID(ctx context.Context, linkID string) (*protocols.SetLinkIDResponse, error) {
	req := &protocols.SetLinkIDRequest{
		LinkID: linkID,
	}

	var result protocols.SetLinkIDResponse
	if err := s.httpClient.Post(ctx, "/auth/set-linkid", req, &result); err != nil {
		return nil, err
	}

	return &result, nil
}

// ValidateAPIKey checks if an API key is valid by making a test request.
func (s *AuthService) ValidateAPIKey(ctx context.Context) error {
	var result protocols.User
	if err := s.httpClient.Get(ctx, "/users/me", &result); err != nil {
		return sdkerrors.NewAuthError("invalid API key")
	}
	return nil
}
