package protocols

// LoginRequest is the request to login with email and verification code.
type LoginRequest struct {
	Identifier string `json:"identifier"`
	Code       string `json:"code"`
}

// LoginResponse is the response from a successful login.
type LoginResponse struct {
	Token string `json:"token"`
	User  User   `json:"user"`
}

// SendCodeRequest is the request to send a verification code.
type SendCodeRequest struct {
	CodeType string `json:"code_type"` // "email"
	Target   string `json:"target"`
}

// SendCodeResponse is the response from sending a verification code.
type SendCodeResponse struct {
	Message          string  `json:"message"`
	VerificationCode *string `json:"code,omitempty"` // Only in dev/test
}

// SetLinkIDRequest is the request to set a user's LinkID.
type SetLinkIDRequest struct {
	LinkID string `json:"linkid"`
}

// SetLinkIDResponse is the response from setting a LinkID.
type SetLinkIDResponse struct {
	Message string `json:"message"`
}

// CheckLinkIDResponse is the response from checking a LinkID availability.
type CheckLinkIDResponse struct {
	Available bool    `json:"available"`
	Message   *string `json:"message,omitempty"`
}
