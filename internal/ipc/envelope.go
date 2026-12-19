package ipc

import (
	"encoding/json"
	"fmt"
	"io"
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
		apiErr = NewError(CodeInternalError, "unknown error", "Run `slpress2app doctor` to inspect installation state.", false)
	}
	apiErr.Schema = SchemaVersion
	apiErr.OK = false
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(apiErr)
}

// AsAPIError extracts an *APIError or wraps any error as INTERNAL_ERROR.
func AsAPIError(err error) *APIError {
	if err == nil {
		return nil
	}
	if apiErr, ok := err.(*APIError); ok {
		apiErr.Schema = SchemaVersion
		apiErr.OK = false
		return apiErr
	}
	return NewError(CodeInternalError, RedactString(err.Error()), "Run `slpress2app doctor` to inspect your workspace.", false)
}
