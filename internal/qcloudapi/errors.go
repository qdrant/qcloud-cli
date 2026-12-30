package qcloudapi

import (
	"errors"
)

// errorCodeMetadata is the response metadata key in which the API names a Qdrant Cloud error code
// (e.g. E1022), more specific than the gRPC status code.
const errorCodeMetadata = "qc-error-code"

// ErrorCodeInvalidPaymentDetails is the Qdrant Cloud error code for an account whose payment details are
// missing or outdated, e.g. when creating a paid resource without a payment method.
const ErrorCodeInvalidPaymentDetails = "E1022"

// Error is a failed API call that carries a Qdrant Cloud error code. It wraps the gRPC error, so
// status.FromError and errors.Is still see it.
type Error struct {
	// Code is the Qdrant Cloud error code, e.g. ErrorCodeInvalidPaymentDetails.
	Code string
	err  error
}

// NewError returns err tagged with the Qdrant Cloud error code.
func NewError(code string, err error) *Error {
	return &Error{Code: code, err: err}
}

func (e *Error) Error() string { return e.err.Error() }

func (e *Error) Unwrap() error { return e.err }

// ErrorCode returns the Qdrant Cloud error code that err carries, or "" when it carries none.
func ErrorCode(err error) string {
	if apiErr, ok := errors.AsType[*Error](err); ok {
		return apiErr.Code
	}

	return ""
}
