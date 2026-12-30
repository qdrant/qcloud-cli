package cli

import (
	"errors"
	"net/url"
	"strings"
	"unicode"
	"unicode/utf8"

	"google.golang.org/genproto/googleapis/rpc/errdetails"
	"google.golang.org/grpc/status"

	"github.com/qdrant/qcloud-cli/internal/qcloudapi"
)

// insufficientScopeReason is the ErrorInfo reason the gateway sets when only the OAuth scope stands in
// the way: the user's role allows the call, the access granted to the CLI does not.
const insufficientScopeReason = "INSUFFICIENT_SCOPE"

// ErrorMessage returns the text to print for err, starting with a capital letter: Go error strings
// start lower case, which reads oddly as a sentence on its own. An error that carries a Qdrant Cloud
// error code has a message meant for the user, so the gRPC framing ("rpc error: code = ... desc = ")
// is left out of it.
func ErrorMessage(err error) string {
	return capitalize(stripGRPCFraming(err))
}

// stripGRPCFraming returns err's text without the gRPC framing when err carries a Qdrant Cloud error
// code, and unchanged otherwise.
func stripGRPCFraming(err error) string {
	msg := err.Error()
	if qcloudapi.ErrorCode(err) == "" {
		return msg
	}

	// Not status.FromError: for a wrapped error it puts the whole chain's text in the message.
	var grpcErr interface{ GRPCStatus() *status.Status }
	if !errors.As(err, &grpcErr) {
		return msg
	}

	st := grpcErr.GRPCStatus()

	return strings.Replace(msg, st.Err().Error(), st.Message(), 1)
}

// capitalize returns s with its first character in upper case.
func capitalize(s string) string {
	r, size := utf8.DecodeRuneInString(s)
	if r == utf8.RuneError {
		return s
	}

	return string(unicode.ToUpper(r)) + s[size:]
}

// ErrorHint returns a line telling the user how to fix err, or "" when there is nothing to add.
// consoleURL and accountID build links into the web console; accountID may be empty.
func ErrorHint(err error, consoleURL, accountID string) string {
	if qcloudapi.ErrorCode(err) == qcloudapi.ErrorCodeInvalidPaymentDetails {
		return paymentHint(consoleURL, accountID)
	}

	var grpcErr interface{ GRPCStatus() *status.Status }
	if !errors.As(err, &grpcErr) {
		return ""
	}

	for _, detail := range grpcErr.GRPCStatus().Details() {
		info, ok := detail.(*errdetails.ErrorInfo)
		if ok && info.GetReason() == insufficientScopeReason {
			scope := info.GetMetadata()["required_scope"]
			if scope == "" {
				scope = "manage"
			}

			return "Your login only has read-only access. Run \"qcloud auth login --scope " + scope + "\" and allow " + scope + " on the consent page."
		}
	}

	return ""
}

// paymentHint asks the user to set up a payment method, linking to the account's payment page when
// the account is known. The error message above it already says what is wrong.
func paymentHint(consoleURL, accountID string) string {
	const noLink = "Add a payment method in the Qdrant Cloud console and try again."
	if accountID == "" {
		return noLink
	}

	link, err := url.JoinPath(strings.TrimRight(consoleURL, "/"), "accounts", accountID, "billing", "payments")
	if err != nil {
		return noLink
	}

	return "Add a payment method at " + link + " and try again."
}
