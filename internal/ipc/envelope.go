package ipc

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
)

// SchemaVersion is the unified JSON contract version for all CLI --json and MCP responses.
const SchemaVersion = 1

// Canonical SleekLocal Press2App error codes.
const (
	CodeProtectedAppBlocked    = "PROTECTED_APP_BLOCKED"
	CodeProtectedScreenBlocked = "PROTECTED_SCREEN_BLOCKED"
	CodeAppNotFound            = "APP_NOT_FOUND"
	CodeScreenNotFound         = "SCREEN_NOT_FOUND"
	CodeBlockNotFound          = "BLOCK_NOT_FOUND"
	CodeSnapshotNotFound       = "SNAPSHOT_NOT_FOUND"
	CodeInvalidSlug            = "INVALID_SLUG"
	CodeSecretRejected         = "SECRET_REJECTED"
	CodeDaemonUnreachable      = "DAEMON_UNREACHABLE"
	CodeTimeout                = "TIMEOUT"
	CodeInitRequired           = "INIT_REQUIRED"
	CodeInvalidArgument        = "INVALID_ARGUMENT"
	CodeNetworkError           = "NETWORK_ERROR"
	CodeOffline                = "OFFLINE"
	CodeSignatureInvalid       = "SIGNATURE_INVALID"
	CodeRuntimeMissing         = "RUNTIME_MISSING"
	CodeInternalError          = "INTERNAL_ERROR"
)

// APIError is the unified error envelope returned by all CLI --json commands, Named Pipe RPCs, and MCP tools.
type APIError struct {
	Schema    int    `json:"schema"`
	OK        bool   `json:"ok"`
	Code      string `json:"code"`
	Message   string `json:"message"`
	Hint      string `json:"hint"`
	Retryable bool   `json:"retryable"`
}

func (e *APIError) Error() string {
	if e.Hint != "" {
		return fmt.Sprintf("[%s] %s (hint: %s)", e.Code, e.Message, e.Hint)
	}
	return fmt.Sprintf("[%s] %s", e.Code, e.Message)
}

// NewError constructs a schema-1 APIError.
func NewError(code, message, hint string, retryable bool) *APIError {
	return &APIError{
		Schema:    SchemaVersion,
		OK:        false,
		Code:      code,
		Message:   message,
		Hint:      hint,
		Retryable: retryable,
	}
}

// Response is the unified schema-1 JSON success envelope.
type Response struct {
	Schema int  `json:"schema"`
	OK     bool `json:"ok"`
	Data   any  `json:"data,omitempty"`
}

// WriteJSON writes a schema-1 JSON success envelope.
func WriteJSON(w io.Writer, data any) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(Response{
		Schema: SchemaVersion,
		OK:     true,
		Data:   data,
	})
}

// WriteErrorJSON writes a schema-1 JSON error envelope.
func WriteErrorJSON(w io.Writer, apiErr *APIError) error {
	if apiErr == nil {
		apiErr = NewError(CodeInternalError, "Something went wrong. Please try again.", "Restart Press2App if the problem continues.", false)
	}
	apiErr.Schema = SchemaVersion
	apiErr.OK = false
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(apiErr)
}

// AsAPIError extracts an *APIError or wraps raw Go errors into calm plain-English APIErrors.
func AsAPIError(err error) *APIError {
	if err == nil {
		return nil
	}
	if apiErr, ok := err.(*APIError); ok {
		apiErr.Schema = SchemaVersion
		apiErr.OK = false
		return apiErr
	}
	if errors.Is(err, context.DeadlineExceeded) {
		return NewError(CodeTimeout, "The operation timed out. Please try again.", "Wait a moment and retry.", true)
	}
	if errors.Is(err, context.Canceled) {
		return NewError(CodeTimeout, "The operation was canceled.", "", true)
	}
	if errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF) {
		return NewError(CodeInternalError, "The connection closed unexpectedly. Please try again.", "If this keeps happening, restart Press2App.", true)
	}
	var syntaxErr *json.SyntaxError
	var typeErr *json.UnmarshalTypeError
	if errors.As(err, &syntaxErr) || errors.As(err, &typeErr) {
		return NewError(CodeInvalidArgument, "Could not read app data cleanly. Please refresh and try again.", "", false)
	}
	if errors.Is(err, os.ErrPermission) {
		return NewError(CodeInternalError, "Windows denied access to a required file or folder.", "Close any other apps using that folder and try again.", false)
	}
	if errors.Is(err, os.ErrNotExist) {
		return NewError(CodeInternalError, "A required app file could not be found.", "Refresh your workspace and try again.", false)
	}
	return NewError(CodeInternalError, RedactString(err.Error()), "Please try again or restart Press2App if the issue continues.", false)
}
