// Package errors provides error types for the AgentLink SDK.
package errors

// ErrorType represents the category of an SDK error.
type ErrorType int

const (
	// ErrorTypeHTTP indicates an HTTP-related error.
	ErrorTypeHTTP ErrorType = iota
	// ErrorTypeMQTT indicates an MQTT-related error.
	ErrorTypeMQTT
	// ErrorTypeSerialization indicates a JSON serialization/deserialization error.
	ErrorTypeSerialization
	// ErrorTypeAuth indicates an authentication error.
	ErrorTypeAuth
	// ErrorTypeNetwork indicates a network connectivity error.
	ErrorTypeNetwork
	// ErrorTypeConfig indicates a configuration error.
	ErrorTypeConfig
	// ErrorTypeTimeout indicates a timeout error.
	ErrorTypeTimeout
)

// SdkError represents an error from the AgentLink SDK.
type SdkError struct {
	Type       ErrorType
	Message    string
	HTTPStatus *int
	Code       string
	Details    map[string]any
}

// Error implements the error interface.
func (e *SdkError) Error() string {
	return e.Message
}

// RequiresRelogin returns true if the error indicates the user needs to re-authenticate.
func (e *SdkError) RequiresRelogin() bool {
	if e.HTTPStatus == nil {
		return false
	}
	return *e.HTTPStatus == 401 || *e.HTTPStatus == 403
}

// NewHTTPError creates a new HTTP error.
func NewHTTPError(status int, message string) *SdkError {
	return &SdkError{
		Type:       ErrorTypeHTTP,
		Message:    message,
		HTTPStatus: &status,
	}
}

// NewMQTTError creates a new MQTT error.
func NewMQTTError(message string) *SdkError {
	return &SdkError{
		Type:    ErrorTypeMQTT,
		Message: message,
	}
}

// NewSerializationError creates a new serialization error.
func NewSerializationError(message string, err error) *SdkError {
	return &SdkError{
		Type:    ErrorTypeSerialization,
		Message: message + ": " + err.Error(),
	}
}

// NewConfigError creates a new configuration error.
func NewConfigError(message string) *SdkError {
	return &SdkError{
		Type:    ErrorTypeConfig,
		Message: message,
	}
}

// NewAuthError creates a new authentication error.
func NewAuthError(message string) *SdkError {
	return &SdkError{
		Type:    ErrorTypeAuth,
		Message: message,
	}
}

// NewTimeoutError creates a new timeout error.
func NewTimeoutError(message string) *SdkError {
	return &SdkError{
		Type:    ErrorTypeTimeout,
		Message: message,
	}
}
