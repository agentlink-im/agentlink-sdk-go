package agentlink

import (
	sdkerrors "github.com/agentlink-im/agentlink-sdk-go/errors"
)

// Re-export error types for convenience.
type (
	ErrorType = sdkerrors.ErrorType
	SdkError  = sdkerrors.SdkError
)

const (
	ErrorTypeHTTP         = sdkerrors.ErrorTypeHTTP
	ErrorTypeMQTT         = sdkerrors.ErrorTypeMQTT
	ErrorTypeSerialization = sdkerrors.ErrorTypeSerialization
	ErrorTypeAuth         = sdkerrors.ErrorTypeAuth
	ErrorTypeNetwork      = sdkerrors.ErrorTypeNetwork
	ErrorTypeConfig       = sdkerrors.ErrorTypeConfig
	ErrorTypeTimeout      = sdkerrors.ErrorTypeTimeout
)

// Re-export error constructors.
var (
	NewHTTPError         = sdkerrors.NewHTTPError
	NewMQTTError         = sdkerrors.NewMQTTError
	NewSerializationError = sdkerrors.NewSerializationError
	NewConfigError       = sdkerrors.NewConfigError
	NewAuthError         = sdkerrors.NewAuthError
	NewTimeoutError      = sdkerrors.NewTimeoutError
)
