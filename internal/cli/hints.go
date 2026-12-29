package cli

import (
	"errors"
	"net/url"
	"strings"

	"google.golang.org/genproto/googleapis/rpc/errdetails"
	"google.golang.org/grpc/status"

	"github.com/qdrant/qcloud-cli/internal/qcloudapi"
)

// insufficientScopeReason is the ErrorInfo reason the gateway sets when only the OAuth scope stands in
// the way: the user's role allows the call, the access granted to the CLI does not.
const insufficientScopeReason = "INSUFFICIENT_SCOPE"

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
// the account is known.
func paymentHint(consoleURL, accountID string) string {
	const msg = "The account has no valid payment method: payment details are missing or outdated."
	if accountID == "" {
		return msg + " Add a payment method in the Qdrant Cloud console and try again."
	}

	link, err := url.JoinPath(strings.TrimRight(consoleURL, "/"), "accounts", accountID, "billing", "payments")
	if err != nil {
		return msg + " Add a payment method in the Qdrant Cloud console and try again."
	}

	return msg + " Add a payment method at " + link + " and try again."
}
