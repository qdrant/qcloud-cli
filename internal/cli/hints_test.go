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
			"Add a payment method at https://cloud.qdrant.io/accounts/acc-1/billing/payments and try again.",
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
		assert.Equal(t, "Add a payment method in the Qdrant Cloud console and try again.", hint)
		assert.NotContains(t, hint, "/accounts/")
	})

	t.Run("another error code has no hint", func(t *testing.T) {
		t.Parallel()
		err := qcloudapi.NewError("E1103", status.Error(codes.ResourceExhausted, "quota"))
		assert.Empty(t, ErrorHint(err, "https://cloud.qdrant.io", "acc-1"))
	})
}

func TestErrorMessage(t *testing.T) {
	t.Parallel()

	t.Run("an error with a Qdrant Cloud error code drops the gRPC framing", func(t *testing.T) {
		t.Parallel()
		err := fmt.Errorf("failed to create cluster: %w", fmt.Errorf("%w (trace ID: abc-123)",
			qcloudapi.NewError(qcloudapi.ErrorCodeInvalidPaymentDetails,
				status.Error(codes.FailedPrecondition, "Payment details missing or outdated"))))
		assert.Equal(t, "Failed to create cluster: Payment details missing or outdated (trace ID: abc-123)", ErrorMessage(err))
	})

	t.Run("a plain gRPC error keeps its status code", func(t *testing.T) {
		t.Parallel()
		err := fmt.Errorf("failed to get cluster: %w", status.Error(codes.NotFound, "cluster not found"))
		assert.Equal(t, "Failed to get cluster: rpc error: code = NotFound desc = cluster not found", ErrorMessage(err))
	})

	t.Run("a non-gRPC error is unchanged", func(t *testing.T) {
		t.Parallel()
		assert.Equal(t, "Plain error", ErrorMessage(fmt.Errorf("plain error")))
	})

	t.Run("an already capitalized or non-letter start is kept", func(t *testing.T) {
		t.Parallel()
		assert.Equal(t, "Cluster not found", ErrorMessage(fmt.Errorf("Cluster not found")))
		assert.Equal(t, `"foo" is not a valid ID`, ErrorMessage(fmt.Errorf(`"foo" is not a valid ID`)))
		assert.Empty(t, ErrorMessage(fmt.Errorf("")))
	})
}
