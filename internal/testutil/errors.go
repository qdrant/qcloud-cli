package testutil

import (
	"context"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"

	"github.com/qdrant/qcloud-cli/internal/qcloudapi"
)

// ErrorWithCode fails a fake RPC the way the API does for a Qdrant Cloud error code: it sets the
// qc-error-code trailer and returns a gRPC status with the given code and message. Call it from a
// MethodSpy handler, with the handler's context.
func ErrorWithCode(ctx context.Context, qcCode string, grpcCode codes.Code, msg string) error {
	_ = grpc.SetTrailer(ctx, metadata.Pairs("qc-error-code", qcCode))
	return status.Error(grpcCode, msg)
}

// InvalidPaymentDetailsError fails a fake RPC as the API does when the account's payment details are
// missing or outdated (E1022).
func InvalidPaymentDetailsError(ctx context.Context) error {
	return ErrorWithCode(ctx, qcloudapi.ErrorCodeInvalidPaymentDetails, codes.FailedPrecondition, "payment details missing or outdated")
}
