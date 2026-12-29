package cli

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/genproto/googleapis/rpc/errdetails"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/qdrant/qcloud-cli/internal/qcloudapi"
)

func TestErrorHint(t *testing.T) {
	t.Parallel()

	st, err := status.New(codes.PermissionDenied, "read only").WithDetails(&errdetails.ErrorInfo{
		Reason:   "INSUFFICIENT_SCOPE",
		Metadata: map[string]string{"required_scope": "manage"},
	})
	require.NoError(t, err)

	// Commands wrap the gRPC error.
	wrapped := fmt.Errorf("failed to create backup: %w", st.Err())
	assert.Equal(t, `Your login only has read-only access. Run "qcloud auth login --scope manage" and allow manage on the consent page.`, ErrorHint(wrapped, "https://cloud.qdrant.io", "acc-1"))

	assert.Empty(t, ErrorHint(status.Error(codes.PermissionDenied, "permission denied - not granted"), "https://cloud.qdrant.io", "acc-1"), "a role denial has no hint")
	assert.Empty(t, ErrorHint(fmt.Errorf("plain error"), "https://cloud.qdrant.io", "acc-1"))
}

func TestErrorHint_PaymentDetails(t *testing.T) {
	t.Parallel()

	// What the interceptor returns for an E1022, wrapped by the command.
	paymentErr := fmt.Errorf("failed to create cluster: %w", qcloudapi.NewError(qcloudapi.ErrorCodeInvalidPaymentDetails,
		status.Error(codes.FailedPrecondition, "payment details missing or outdated")))

	t.Run("links to the account's payment page", func(t *testing.T) {
		t.Parallel()
		assert.Equal(t,
			"The account has no valid payment method: payment details are missing or outdated. Add a payment method at https://cloud.qdrant.io/accounts/acc-1/billing/payments and try again.",
			ErrorHint(paymentErr, "https://cloud.qdrant.io", "acc-1"))
	})

	t.Run("uses the configured console URL", func(t *testing.T) {
		t.Parallel()
		assert.Contains(t,
			ErrorHint(paymentErr, "https://cloud.staging-cloud.qdrant.io/", "acc-1"),
			"https://cloud.staging-cloud.qdrant.io/accounts/acc-1/billing/payments ")
	})

	t.Run("without an account it gives no link", func(t *testing.T) {
		t.Parallel()
		hint := ErrorHint(paymentErr, "https://cloud.qdrant.io", "")
		assert.Contains(t, hint, "payment details are missing or outdated")
		assert.NotContains(t, hint, "/accounts/")
	})

	t.Run("another error code has no hint", func(t *testing.T) {
		t.Parallel()
		err := qcloudapi.NewError("E1103", status.Error(codes.ResourceExhausted, "quota"))
		assert.Empty(t, ErrorHint(err, "https://cloud.qdrant.io", "acc-1"))
	})
}
