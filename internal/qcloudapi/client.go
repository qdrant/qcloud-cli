package qcloudapi

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"golang.org/x/oauth2"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"

	accountv1 "github.com/qdrant/qdrant-cloud-public-api/gen/go/qdrant/cloud/account/v1"
	authv1 "github.com/qdrant/qdrant-cloud-public-api/gen/go/qdrant/cloud/auth/v1"
	bookingv1 "github.com/qdrant/qdrant-cloud-public-api/gen/go/qdrant/cloud/booking/v1"
	clusterauthv2 "github.com/qdrant/qdrant-cloud-public-api/gen/go/qdrant/cloud/cluster/auth/v2"
	backupv1 "github.com/qdrant/qdrant-cloud-public-api/gen/go/qdrant/cloud/cluster/backup/v1"
	clusterv1 "github.com/qdrant/qdrant-cloud-public-api/gen/go/qdrant/cloud/cluster/v1"
	hybridv1 "github.com/qdrant/qdrant-cloud-public-api/gen/go/qdrant/cloud/hybrid/v1"
	iamv1 "github.com/qdrant/qdrant-cloud-public-api/gen/go/qdrant/cloud/iam/v1"
	meteringv1 "github.com/qdrant/qdrant-cloud-public-api/gen/go/qdrant/cloud/metering/v1"
	monitoringv1 "github.com/qdrant/qdrant-cloud-public-api/gen/go/qdrant/cloud/monitoring/v1"
	platformv1 "github.com/qdrant/qdrant-cloud-public-api/gen/go/qdrant/cloud/platform/v1"
	serverlessmonitoringv1 "github.com/qdrant/qdrant-cloud-public-api/gen/go/qdrant/cloud/serverless/monitoring/v1"
	serverlessplatformv1 "github.com/qdrant/qdrant-cloud-public-api/gen/go/qdrant/cloud/serverless/platform/v1"
	serverlessquotav1 "github.com/qdrant/qdrant-cloud-public-api/gen/go/qdrant/cloud/serverless/quota/v1"
	spaceauthv1 "github.com/qdrant/qdrant-cloud-public-api/gen/go/qdrant/cloud/serverless/space/auth/v1"
	spacebackupv1 "github.com/qdrant/qdrant-cloud-public-api/gen/go/qdrant/cloud/serverless/space/backup/v1"
	spacedatasetv1 "github.com/qdrant/qdrant-cloud-public-api/gen/go/qdrant/cloud/serverless/space/dataset/v1"
	spacev1 "github.com/qdrant/qdrant-cloud-public-api/gen/go/qdrant/cloud/serverless/space/v1"
)

// Client wraps a gRPC connection to the Qdrant Cloud API.
type Client struct {
	conn                  *grpc.ClientConn
	cluster               *ClusterClient
	booking               bookingv1.BookingServiceClient
	platform              platformv1.PlatformServiceClient
	databaseApiKey        clusterauthv2.DatabaseApiKeyServiceClient
	backup                backupv1.BackupServiceClient
	hybrid                hybridv1.HybridCloudServiceClient
	monitoring            monitoringv1.MonitoringServiceClient
	auth                  authv1.AuthServiceClient
	iam                   iamv1.IAMServiceClient
	account               accountv1.AccountServiceClient
	metering              meteringv1.MeteringServiceClient
	serverlessSpace       spacev1.SpaceServiceClient
	serverlessSpaceApiKey spaceauthv1.SpaceApiKeyServiceClient
	serverlessBackup      spacebackupv1.BackupServiceClient
	serverlessPlatform    serverlessplatformv1.PlatformServiceClient
	serverlessQuota       serverlessquotav1.QuotaServiceClient
	serverlessMonitoring  serverlessmonitoringv1.MonitoringServiceClient
	serverlessDataset     spacedatasetv1.SampleDatasetServiceClient
}

// New creates a new gRPC client connected to the given endpoint with the given API key.
func New(ctx context.Context, endpoint, apiKey, version string) (*Client, error) {
	return NewWithDialOptions(endpoint, apiKey,
		grpc.WithTransportCredentials(credentials.NewClientTLSFromCert(nil, "")),
		grpc.WithUserAgent("qcloud-cli/"+version),
	)
}

// NewWithTokenSource creates a client that sends Authorization: Bearer <token> with a token from ts on
// every call, so a token that expires during a long command (such as --wait) is refreshed.
func NewWithTokenSource(ctx context.Context, endpoint string, ts oauth2.TokenSource, version string) (*Client, error) {
	return newWithAuthorization(endpoint, "",
		grpc.WithTransportCredentials(credentials.NewClientTLSFromCert(nil, "")),
		grpc.WithPerRPCCredentials(bearerCredentials{ts: ts}),
		grpc.WithUserAgent("qcloud-cli/"+version),
	)
}

// NewWithDialOptions creates a Client with the auth interceptor always applied,
// plus any additional dial options (e.g. custom transport for testing).
func NewWithDialOptions(endpoint, apiKey string, opts ...grpc.DialOption) (*Client, error) {
	header := ""
	if apiKey != "" {
		header = "apikey " + apiKey
	}

	return newWithAuthorization(endpoint, header, opts...)
}

func newWithAuthorization(endpoint, authorization string, opts ...grpc.DialOption) (*Client, error) {
	all := append([]grpc.DialOption{grpc.WithUnaryInterceptor(authInterceptor(authorization))}, opts...)
	conn, err := grpc.NewClient(endpoint, all...)
	if err != nil {
		return nil, err
	}

	return newFromConn(conn), nil
}

func newFromConn(conn *grpc.ClientConn) *Client {
	return &Client{
		conn:                  conn,
		cluster:               &ClusterClient{ClusterServiceClient: clusterv1.NewClusterServiceClient(conn)},
		booking:               bookingv1.NewBookingServiceClient(conn),
		platform:              platformv1.NewPlatformServiceClient(conn),
		databaseApiKey:        clusterauthv2.NewDatabaseApiKeyServiceClient(conn),
		backup:                backupv1.NewBackupServiceClient(conn),
		hybrid:                hybridv1.NewHybridCloudServiceClient(conn),
		monitoring:            monitoringv1.NewMonitoringServiceClient(conn),
		auth:                  authv1.NewAuthServiceClient(conn),
		iam:                   iamv1.NewIAMServiceClient(conn),
		account:               accountv1.NewAccountServiceClient(conn),
		metering:              meteringv1.NewMeteringServiceClient(conn),
		serverlessSpace:       spacev1.NewSpaceServiceClient(conn),
		serverlessSpaceApiKey: spaceauthv1.NewSpaceApiKeyServiceClient(conn),
		serverlessBackup:      spacebackupv1.NewBackupServiceClient(conn),
		serverlessPlatform:    serverlessplatformv1.NewPlatformServiceClient(conn),
		serverlessQuota:       serverlessquotav1.NewQuotaServiceClient(conn),
		serverlessMonitoring:  serverlessmonitoringv1.NewMonitoringServiceClient(conn),
		serverlessDataset:     spacedatasetv1.NewSampleDatasetServiceClient(conn),
	}
}

// Cluster returns the ClusterService gRPC client.
func (c *Client) Cluster() *ClusterClient {
	return c.cluster
}

// Booking returns the BookingService gRPC client.
func (c *Client) Booking() bookingv1.BookingServiceClient {
	return c.booking
}

// Platform returns the PlatformService gRPC client.
func (c *Client) Platform() platformv1.PlatformServiceClient {
	return c.platform
}

// DatabaseApiKey returns the DatabaseApiKeyService gRPC client.
func (c *Client) DatabaseApiKey() clusterauthv2.DatabaseApiKeyServiceClient {
	return c.databaseApiKey
}

// Backup returns the BackupService gRPC client.
func (c *Client) Backup() backupv1.BackupServiceClient {
	return c.backup
}

// Hybrid returns the HybridCloudService gRPC client.
func (c *Client) Hybrid() hybridv1.HybridCloudServiceClient {
	return c.hybrid
}

// Monitoring returns the MonitoringService gRPC client.
func (c *Client) Monitoring() monitoringv1.MonitoringServiceClient {
	return c.monitoring
}

// Auth returns the AuthService gRPC client.
func (c *Client) Auth() authv1.AuthServiceClient {
	return c.auth
}

// IAM returns the IAMService gRPC client.
func (c *Client) IAM() iamv1.IAMServiceClient {
	return c.iam
}

// Account returns the AccountService gRPC client.
func (c *Client) Account() accountv1.AccountServiceClient {
	return c.account
}

// Metering returns the MeteringService gRPC client.
func (c *Client) Metering() meteringv1.MeteringServiceClient {
	return c.metering
}

// ServerlessSpace returns the serverless SpaceService gRPC client.
func (c *Client) ServerlessSpace() spacev1.SpaceServiceClient {
	return c.serverlessSpace
}

// ServerlessSpaceApiKey returns the serverless SpaceApiKeyService gRPC client.
func (c *Client) ServerlessSpaceApiKey() spaceauthv1.SpaceApiKeyServiceClient {
	return c.serverlessSpaceApiKey
}

// ServerlessBackup returns the serverless BackupService gRPC client.
func (c *Client) ServerlessBackup() spacebackupv1.BackupServiceClient {
	return c.serverlessBackup
}

// ServerlessPlatform returns the serverless PlatformService gRPC client.
func (c *Client) ServerlessPlatform() serverlessplatformv1.PlatformServiceClient {
	return c.serverlessPlatform
}

// ServerlessQuota returns the serverless QuotaService gRPC client.
func (c *Client) ServerlessQuota() serverlessquotav1.QuotaServiceClient {
	return c.serverlessQuota
}

// ServerlessMonitoring returns the serverless MonitoringService gRPC client.
func (c *Client) ServerlessMonitoring() serverlessmonitoringv1.MonitoringServiceClient {
	return c.serverlessMonitoring
}

// ServerlessSampleDataset returns the serverless SampleDatasetService gRPC client.
func (c *Client) ServerlessSampleDataset() spacedatasetv1.SampleDatasetServiceClient {
	return c.serverlessDataset
}

// Close closes the underlying gRPC connection.
func (c *Client) Close() error {
	return c.conn.Close()
}

// bearerCredentials sends the access token from ts on every call. It is what grpc's
// credentials/oauth.TokenSource does, without its dependency on the Google Cloud packages, and a token
// that cannot be had (an ended login) fails the call as Unauthenticated instead of Unavailable.
type bearerCredentials struct {
	ts oauth2.TokenSource
}

func (b bearerCredentials) GetRequestMetadata(context.Context, ...string) (map[string]string, error) {
	tok, err := b.ts.Token()
	if err != nil {
		return nil, status.Error(codes.Unauthenticated, err.Error())
	}

	return map[string]string{"authorization": tok.Type() + " " + tok.AccessToken}, nil
}

func (bearerCredentials) RequireTransportSecurity() bool {
	return true
}

const traceIDTrailer = "qc-trace-id"

func authInterceptor(authorization string) grpc.UnaryClientInterceptor {
	return func(
		ctx context.Context,
		method string,
		req, reply any,
		cc *grpc.ClientConn,
		invoker grpc.UnaryInvoker,
		opts ...grpc.CallOption,
	) error {
		var header, trailer metadata.MD
		opts = append(opts, grpc.Header(&header), grpc.Trailer(&trailer))
		if authorization != "" {
			ctx = metadata.AppendToOutgoingContext(ctx, "authorization", authorization)
		}

		err := invoker(ctx, method, req, reply, cc, opts...)
		if err != nil {
			// A failed call usually answers trailers-only, but the code may come in either.
			if code := firstValue(errorCodeMetadata, trailer, header); code != "" {
				err = NewError(code, err)
			}

			// The gateway may repeat the same trace ID; show each one once.
			if ids := uniqueValues(trailer.Get(traceIDTrailer)); len(ids) > 0 {
				return fmt.Errorf("%w (trace ID: %s)", err, strings.Join(ids, "|"))
			}
		}

		return err
	}
}

// firstValue returns the first value of key in the first of mds that has one, or "".
func firstValue(key string, mds ...metadata.MD) string {
	for _, md := range mds {
		if v := md.Get(key); len(v) > 0 && v[0] != "" {
			return v[0]
		}
	}

	return ""
}

// uniqueValues returns the non-empty values in order, each one once.
func uniqueValues(values []string) []string {
	var out []string
	for _, v := range values {
		if v != "" && !slices.Contains(out, v) {
			out = append(out, v)
		}
	}

	return out
}
