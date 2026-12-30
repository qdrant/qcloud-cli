package cluster_test

import (
	"context"
	"encoding/json"
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	bookingv1 "github.com/qdrant/qdrant-cloud-public-api/gen/go/qdrant/cloud/booking/v1"
	clusterv1 "github.com/qdrant/qdrant-cloud-public-api/gen/go/qdrant/cloud/cluster/v1"
	commonv1 "github.com/qdrant/qdrant-cloud-public-api/gen/go/qdrant/cloud/common/v1"

	"github.com/qdrant/qcloud-cli/internal/cli"
	"github.com/qdrant/qcloud-cli/internal/qcloudapi"
	"github.com/qdrant/qcloud-cli/internal/testutil"
)

func TestCreateCluster_WithLabels(t *testing.T) {
	env := testutil.NewTestEnv(t)

	env.Server.CreateClusterCalls.Returns(&clusterv1.CreateClusterResponse{
		Cluster: &clusterv1.Cluster{Id: "cluster-labeled"},
	}, nil)

	_, _, err := testutil.Exec(t, env,
		"cluster", "create",
		"--name", "my-cluster",
		"--cloud-provider", "aws",
		"--cloud-region", "us-east-1",
		"--package", "00000000-0000-0000-0000-000000000001",
		"--label", "env=prod",
		"--label", "team=platform",
	)
	require.NoError(t, err)

	req, ok := env.Server.CreateClusterCalls.Last()
	require.True(t, ok)
	capturedLabels := make(map[string]string)
	for _, kv := range req.GetCluster().GetLabels() {
		capturedLabels[kv.GetKey()] = kv.GetValue()
	}

	assert.Equal(t, map[string]string{"env": "prod", "team": "platform"}, capturedLabels)
}

func TestCreateCluster_NoWait(t *testing.T) {
	env := testutil.NewTestEnv(t)

	env.Server.CreateClusterCalls.Always(func(_ context.Context, req *clusterv1.CreateClusterRequest) (*clusterv1.CreateClusterResponse, error) {
		return &clusterv1.CreateClusterResponse{
			Cluster: &clusterv1.Cluster{
				Id:   "cluster-abc",
				Name: req.GetCluster().GetName(),
			},
		}, nil
	})
	env.Server.GetClusterCalls.Returns(&clusterv1.GetClusterResponse{
		Cluster: &clusterv1.Cluster{
			State: &clusterv1.ClusterState{Phase: clusterv1.ClusterPhase_CLUSTER_PHASE_CREATING},
		},
	}, nil)

	stdout, _, err := testutil.Exec(t, env,
		"cluster", "create",
		"--name", "my-cluster",
		"--cloud-provider", "aws",
		"--cloud-region", "us-east-1",
		"--package", "00000000-0000-0000-0000-000000000001",
	)
	require.NoError(t, err)
	assert.Contains(t, stdout, "cluster-abc")
	assert.Equal(t, 0, env.Server.GetClusterCalls.Count(), "GetCluster should not be called without --wait")
}

func TestCreateCluster_WaitSuccess(t *testing.T) {
	env := testutil.NewTestEnv(t)

	env.Server.CreateClusterCalls.Always(func(_ context.Context, req *clusterv1.CreateClusterRequest) (*clusterv1.CreateClusterResponse, error) {
		return &clusterv1.CreateClusterResponse{
			Cluster: &clusterv1.Cluster{
				Id:   "cluster-xyz",
				Name: req.GetCluster().GetName(),
			},
		}, nil
	})
	env.Server.GetClusterCalls.
		OnCall(0, func(_ context.Context, _ *clusterv1.GetClusterRequest) (*clusterv1.GetClusterResponse, error) {
			return &clusterv1.GetClusterResponse{
				Cluster: &clusterv1.Cluster{
					Id:    "cluster-xyz",
					State: &clusterv1.ClusterState{Phase: clusterv1.ClusterPhase_CLUSTER_PHASE_CREATING},
				},
			}, nil
		}).
		OnCall(1, func(_ context.Context, _ *clusterv1.GetClusterRequest) (*clusterv1.GetClusterResponse, error) {
			return &clusterv1.GetClusterResponse{
				Cluster: &clusterv1.Cluster{
					Id:    "cluster-xyz",
					State: &clusterv1.ClusterState{Phase: clusterv1.ClusterPhase_CLUSTER_PHASE_CREATING},
				},
			}, nil
		}).
		Always(func(_ context.Context, _ *clusterv1.GetClusterRequest) (*clusterv1.GetClusterResponse, error) {
			return &clusterv1.GetClusterResponse{
				Cluster: &clusterv1.Cluster{
					Id: "cluster-xyz",
					State: &clusterv1.ClusterState{
						Phase:    clusterv1.ClusterPhase_CLUSTER_PHASE_HEALTHY,
						Endpoint: &clusterv1.ClusterEndpoint{Url: "https://xyz.aws.cloud.qdrant.io"},
					},
				},
			}, nil
		})

	stdout, stderr, err := testutil.Exec(t, env,
		"cluster", "create",
		"--name", "my-cluster",
		"--cloud-provider", "aws",
		"--cloud-region", "us-east-1",
		"--package", "00000000-0000-0000-0000-000000000001",
		"--wait",
		"--wait-timeout", "30s",
		"--wait-poll-interval", "10ms",
	)
	require.NoError(t, err)
	assert.Contains(t, stderr, "phase=CREATING")
	assert.Contains(t, stdout, "cluster-xyz")
	assert.Contains(t, stdout, "ready")
	assert.Contains(t, stdout, "https://xyz.aws.cloud.qdrant.io")
}

func TestCreateCluster_WaitFailure(t *testing.T) {
	env := testutil.NewTestEnv(t)

	env.Server.CreateClusterCalls.Returns(&clusterv1.CreateClusterResponse{
		Cluster: &clusterv1.Cluster{Id: "cluster-fail"},
	}, nil)
	env.Server.GetClusterCalls.Returns(&clusterv1.GetClusterResponse{
		Cluster: &clusterv1.Cluster{
			Id: "cluster-fail",
			State: &clusterv1.ClusterState{
				Phase:  clusterv1.ClusterPhase_CLUSTER_PHASE_FAILED_TO_CREATE,
				Reason: "quota exceeded",
			},
		},
	}, nil)

	stdout, _, err := testutil.Exec(t, env,
		"cluster", "create",
		"--name", "my-cluster",
		"--cloud-provider", "aws",
		"--cloud-region", "us-east-1",
		"--package", "00000000-0000-0000-0000-000000000001",
		"--wait",
		"--wait-timeout", "30s",
		"--wait-poll-interval", "10ms",
	)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "cluster cluster-fail was created but did not become healthy")
	assert.Contains(t, err.Error(), "FAILED_TO_CREATE")
	assert.Contains(t, err.Error(), "quota exceeded")
	assert.Contains(t, stdout, "Cluster cluster-fail () created successfully.")
}

func TestCreateCluster_WaitFailureJSON(t *testing.T) {
	env := testutil.NewTestEnv(t)

	env.Server.CreateClusterCalls.Returns(&clusterv1.CreateClusterResponse{
		Cluster: &clusterv1.Cluster{Id: "cluster-fail"},
	}, nil)
	env.Server.GetClusterCalls.Returns(&clusterv1.GetClusterResponse{
		Cluster: &clusterv1.Cluster{
			Id:    "cluster-fail",
			State: &clusterv1.ClusterState{Phase: clusterv1.ClusterPhase_CLUSTER_PHASE_FAILED_TO_CREATE},
		},
	}, nil)

	stdout, _, err := testutil.Exec(t, env,
		"cluster", "create",
		"--name", "my-cluster",
		"--cloud-provider", "aws",
		"--cloud-region", "us-east-1",
		"--package", "00000000-0000-0000-0000-000000000001",
		"--wait",
		"--wait-poll-interval", "10ms",
		"--json",
	)
	require.Error(t, err)

	var result struct {
		ID string `json:"id"`
	}
	require.NoError(t, json.Unmarshal([]byte(stdout), &result))
	assert.Equal(t, "cluster-fail", result.ID)
}

func TestCreateCluster_WaitTimeout(t *testing.T) {
	env := testutil.NewTestEnv(t)

	env.Server.CreateClusterCalls.Returns(&clusterv1.CreateClusterResponse{
		Cluster: &clusterv1.Cluster{Id: "cluster-slow"},
	}, nil)
	env.Server.GetClusterCalls.Returns(&clusterv1.GetClusterResponse{
		Cluster: &clusterv1.Cluster{
			Id:    "cluster-slow",
			State: &clusterv1.ClusterState{Phase: clusterv1.ClusterPhase_CLUSTER_PHASE_CREATING},
		},
	}, nil)

	_, _, err := testutil.Exec(t, env,
		"cluster", "create",
		"--name", "my-cluster",
		"--cloud-provider", "aws",
		"--cloud-region", "us-east-1",
		"--package", "00000000-0000-0000-0000-000000000001",
		"--wait",
		"--wait-timeout", "200ms",
		"--wait-poll-interval", "10ms",
	)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "timed out")
}

func TestCreateCluster_PackageByUUID(t *testing.T) {
	env := testutil.NewTestEnv(t)

	env.BookingServer.ListPackagesCalls.Returns(&bookingv1.ListPackagesResponse{}, nil)
	env.Server.CreateClusterCalls.Returns(&clusterv1.CreateClusterResponse{
		Cluster: &clusterv1.Cluster{Id: "cluster-pkg-uuid"},
	}, nil)

	_, _, err := testutil.Exec(t, env,
		"cluster", "create",
		"--name", "my-cluster",
		"--cloud-provider", "aws",
		"--cloud-region", "us-east-1",
		"--package", "550e8400-e29b-41d4-a716-446655440000",
	)
	require.NoError(t, err)
	assert.Equal(t, 0, env.BookingServer.ListPackagesCalls.Count(), "ListPackages should not be called for UUID input")

	req, ok := env.Server.CreateClusterCalls.Last()
	require.True(t, ok)
	assert.Equal(t, "550e8400-e29b-41d4-a716-446655440000", req.GetCluster().GetConfiguration().GetPackageId())
}

func TestCreateCluster_PackageByName(t *testing.T) {
	env := testutil.NewTestEnv(t)

	env.BookingServer.ListPackagesCalls.Returns(&bookingv1.ListPackagesResponse{
		Items: []*bookingv1.Package{
			{Id: "pkg-uuid-123", Name: "starter"},
		},
	}, nil)
	env.Server.CreateClusterCalls.Returns(&clusterv1.CreateClusterResponse{
		Cluster: &clusterv1.Cluster{Id: "cluster-named-pkg"},
	}, nil)

	_, _, err := testutil.Exec(t, env,
		"cluster", "create",
		"--name", "my-cluster",
		"--cloud-provider", "aws",
		"--cloud-region", "us-east-1",
		"--package", "starter",
	)
	require.NoError(t, err)

	req, ok := env.Server.CreateClusterCalls.Last()
	require.True(t, ok)
	assert.Equal(t, "pkg-uuid-123", req.GetCluster().GetConfiguration().GetPackageId())

	listReq, ok := env.BookingServer.ListPackagesCalls.Last()
	require.True(t, ok)
	require.NotNil(t, listReq.MultiAz, "multi-AZ packages must be excluded without --multi-az")
	assert.False(t, *listReq.MultiAz)
}

func TestCreateCluster_PackageByNameMultiAZ(t *testing.T) {
	env := testutil.NewTestEnv(t)

	env.BookingServer.ListPackagesCalls.Returns(&bookingv1.ListPackagesResponse{
		Items: []*bookingv1.Package{
			{Id: "pkg-multiaz", Name: "starter", MultiAz: true},
		},
	}, nil)
	env.Server.CreateClusterCalls.Returns(&clusterv1.CreateClusterResponse{
		Cluster: &clusterv1.Cluster{Id: "cluster-named-multiaz-pkg"},
	}, nil)

	_, _, err := testutil.Exec(t, env,
		"cluster", "create",
		"--name", "my-cluster",
		"--cloud-provider", "aws",
		"--cloud-region", "us-east-1",
		"--package", "starter",
		"--multi-az",
	)
	require.NoError(t, err)

	req, ok := env.Server.CreateClusterCalls.Last()
	require.True(t, ok)
	assert.Equal(t, "pkg-multiaz", req.GetCluster().GetConfiguration().GetPackageId())

	listReq, ok := env.BookingServer.ListPackagesCalls.Last()
	require.True(t, ok)
	require.NotNil(t, listReq.MultiAz)
	assert.True(t, *listReq.MultiAz)
}

func TestCreateCluster_PackageNameNotFound(t *testing.T) {
	env := testutil.NewTestEnv(t)

	env.BookingServer.ListPackagesCalls.Returns(&bookingv1.ListPackagesResponse{}, nil)

	_, _, err := testutil.Exec(t, env,
		"cluster", "create",
		"--name", "my-cluster",
		"--cloud-provider", "aws",
		"--cloud-region", "us-east-1",
		"--package", "starter",
	)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "starter")
}

func TestCreateCluster_AutoGeneratedName(t *testing.T) {
	env := testutil.NewTestEnv(t)

	env.Server.SuggestClusterNameCalls.Returns(&clusterv1.SuggestClusterNameResponse{Name: "eager-pelican"}, nil)
	env.Server.CreateClusterCalls.Returns(&clusterv1.CreateClusterResponse{
		Cluster: &clusterv1.Cluster{Id: "cluster-auto", Name: "eager-pelican"},
	}, nil)

	_, _, err := testutil.Exec(t, env,
		"cluster", "create",
		"--cloud-provider", "aws",
		"--cloud-region", "us-east-1",
		"--package", "00000000-0000-0000-0000-000000000001",
	)
	require.NoError(t, err)

	req, ok := env.Server.CreateClusterCalls.Last()
	require.True(t, ok)
	assert.Equal(t, "eager-pelican", req.GetCluster().GetName())
}

func TestCreateCluster_PackageByResources(t *testing.T) {
	env := testutil.NewTestEnv(t)

	// API returns "4Gi" (without trailing B), user passes "4GiB" -- numeric comparison handles the mismatch.
	env.BookingServer.ListPackagesCalls.Returns(&bookingv1.ListPackagesResponse{
		Items: []*bookingv1.Package{
			{
				Id:   "pkg-res-1",
				Name: "starter",
				ResourceConfiguration: &bookingv1.ResourceConfiguration{
					Cpu:  "1000m",
					Ram:  "4Gi",
					Disk: "100GiB",
				},
			},
		},
	}, nil)
	env.Server.CreateClusterCalls.Returns(&clusterv1.CreateClusterResponse{
		Cluster: &clusterv1.Cluster{Id: "cluster-by-resources"},
	}, nil)

	_, _, err := testutil.Exec(t, env,
		"cluster", "create",
		"--name", "my-cluster",
		"--cloud-provider", "aws",
		"--cloud-region", "us-east-1",
		"--cpu", "1",
		"--ram", "4GiB",
		"--disk", "100GiB",
	)
	require.NoError(t, err)

	req, ok := env.Server.CreateClusterCalls.Last()
	require.True(t, ok)
	assert.Equal(t, "pkg-res-1", req.GetCluster().GetConfiguration().GetPackageId())
	assert.Nil(t, req.GetCluster().GetConfiguration().GetAdditionalResources(), "no additional disk expected when requested == package disk")
}

func TestCreateCluster_PackageByResourcesPartial(t *testing.T) {
	env := testutil.NewTestEnv(t)

	env.BookingServer.ListPackagesCalls.Returns(&bookingv1.ListPackagesResponse{
		Items: []*bookingv1.Package{
			{
				Id:   "pkg-cpu-only",
				Name: "starter",
				ResourceConfiguration: &bookingv1.ResourceConfiguration{
					Cpu:  "500m",
					Ram:  "1Gi",
					Disk: "50GiB",
				},
			},
		},
	}, nil)
	env.Server.CreateClusterCalls.Returns(&clusterv1.CreateClusterResponse{
		Cluster: &clusterv1.Cluster{Id: "cluster-cpu-only"},
	}, nil)

	_, _, err := testutil.Exec(t, env,
		"cluster", "create",
		"--name", "my-cluster",
		"--cloud-provider", "aws",
		"--cloud-region", "us-east-1",
		"--cpu", "500m",
	)
	require.NoError(t, err)

	req, ok := env.Server.CreateClusterCalls.Last()
	require.True(t, ok)
	assert.Equal(t, "pkg-cpu-only", req.GetCluster().GetConfiguration().GetPackageId())
}

func TestCreateCluster_PackageByResourcesNoMatch(t *testing.T) {
	env := testutil.NewTestEnv(t)

	env.BookingServer.ListPackagesCalls.Returns(&bookingv1.ListPackagesResponse{
		Items: []*bookingv1.Package{
			{
				Id:   "pkg-other",
				Name: "starter",
				ResourceConfiguration: &bookingv1.ResourceConfiguration{
					Cpu: "500m",
				},
			},
		},
	}, nil)

	_, _, err := testutil.Exec(t, env,
		"cluster", "create",
		"--name", "my-cluster",
		"--cloud-provider", "aws",
		"--cloud-region", "us-east-1",
		"--cpu", "9999m",
	)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "no package found")
}

func TestCreateCluster_PackageByResourcesNoMatchSuggestsClosest(t *testing.T) {
	env := testutil.NewTestEnv(t)

	pkg := func(name, cpu, ram, disk string) *bookingv1.Package {
		return &bookingv1.Package{
			Id:   "pkg-" + name,
			Name: name,
			ResourceConfiguration: &bookingv1.ResourceConfiguration{
				Cpu:  cpu,
				Ram:  ram,
				Disk: disk,
			},
		}
	}
	env.BookingServer.ListPackagesCalls.Returns(&bookingv1.ListPackagesResponse{
		Items: []*bookingv1.Package{
			pkg("large", "4000m", "16GiB", "128Gi"),
			pkg("tiny", "500m", "1GiB", "8GiB"),
			pkg("medium", "2000m", "8GiB", "64GiB"),
			pkg("small", "1000m", "4GiB", "32GiB"),
		},
	}, nil)

	_, _, err := testutil.Exec(t, env,
		"cluster", "create",
		"--name", "my-cluster",
		"--cloud-provider", "aws",
		"--cloud-region", "us-east-1",
		"--cpu", "2",
		"--ram", "4GiB",
	)
	require.Error(t, err)
	assert.Equal(t, `no package found matching cpu="2" ram="4GiB"
smallest package that fits: medium (cpu=2 ram=8GiB)
closest available packages:
  NAME     CPU   RAM     DISK
  medium   2     8GiB    64GiB
  small    1     4GiB    32GiB
  large    4     16GiB   128GiB
  tiny     0.5   1GiB    8GiB
use 'package list' to see all available packages`, err.Error())
	assert.Equal(t, 0, env.Server.CreateClusterCalls.Count())
}

func TestCreateCluster_PackageByResourcesNoMatchSuggestsSmallestFitFirst(t *testing.T) {
	env := testutil.NewTestEnv(t)

	pkg := func(name, cpu, ram string) *bookingv1.Package {
		return &bookingv1.Package{
			Id:                    "pkg-" + name,
			Name:                  name,
			ResourceConfiguration: &bookingv1.ResourceConfiguration{Cpu: cpu, Ram: ram, Disk: "16Gi"},
		}
	}
	env.BookingServer.ListPackagesCalls.Returns(&bookingv1.ListPackagesResponse{
		Items: []*bookingv1.Package{
			pkg("gpx1", "500m", "2Gi"),
			pkg("mx1", "500m", "4Gi"),
			pkg("mx2", "1000m", "8Gi"),
			pkg("mx3", "2000m", "16Gi"),
			pkg("gpx4", "4000m", "16Gi"),
		},
	}, nil)

	_, _, err := testutil.Exec(t, env,
		"cluster", "create",
		"--name", "my-cluster",
		"--cloud-provider", "aws",
		"--cloud-region", "eu-central-1",
		"--cpu", "0.5",
		"--ram", "12Gi",
	)
	require.Error(t, err)
	assert.Equal(t, `no package found matching cpu="0.5" ram="12GiB"
smallest package that fits: mx3 (cpu=2 ram=16GiB)
closest available packages:
  NAME   CPU   RAM     DISK
  mx3    2     16GiB   16GiB
  mx1    0.5   4GiB    16GiB
  mx2    1     8GiB    16GiB
  gpx1   0.5   2GiB    16GiB
  gpx4   4     16GiB   16GiB
use 'package list' to see all available packages`, err.Error())
}

func TestCreateCluster_PackageByResourcesNoMatchPicksLeastRAMFit(t *testing.T) {
	env := testutil.NewTestEnv(t)

	pkg := func(name, cpu, ram string) *bookingv1.Package {
		return &bookingv1.Package{
			Id:                    "pkg-" + name,
			Name:                  name,
			ResourceConfiguration: &bookingv1.ResourceConfiguration{Cpu: cpu, Ram: ram, Disk: "32Gi"},
		}
	}
	env.BookingServer.ListPackagesCalls.Returns(&bookingv1.ListPackagesResponse{
		Items: []*bookingv1.Package{
			pkg("a", "2000m", "64Gi"),
			pkg("b", "4000m", "16Gi"),
		},
	}, nil)

	// a matches the CPU exactly, but b is the smaller fit because it has less RAM.
	_, _, err := testutil.Exec(t, env,
		"cluster", "create",
		"--name", "my-cluster",
		"--cloud-provider", "aws",
		"--cloud-region", "us-east-1",
		"--cpu", "2",
		"--ram", "8Gi",
	)
	require.Error(t, err)
	assert.Equal(t, `no package found matching cpu="2" ram="8GiB"
smallest package that fits: b (cpu=4 ram=16GiB)
closest available packages:
  NAME   CPU   RAM     DISK
  b      4     16GiB   32GiB
  a      2     64GiB   32GiB
use 'package list' to see all available packages`, err.Error())
}

func TestCreateCluster_PackageByResourcesNoMatchCPUOnlyPicksLeastRAMFit(t *testing.T) {
	env := testutil.NewTestEnv(t)

	pkg := func(name, cpu, ram string) *bookingv1.Package {
		return &bookingv1.Package{
			Id:                    "pkg-" + name,
			Name:                  name,
			ResourceConfiguration: &bookingv1.ResourceConfiguration{Cpu: cpu, Ram: ram, Disk: "32Gi"},
		}
	}
	env.BookingServer.ListPackagesCalls.Returns(&bookingv1.ListPackagesResponse{
		Items: []*bookingv1.Package{
			pkg("big", "4000m", "64Gi"),
			pkg("lean", "4000m", "16Gi"),
			pkg("huge", "8000m", "8Gi"),
			pkg("small", "2000m", "8Gi"),
		},
	}, nil)

	// Every 4+ CPU package fits a --cpu-only request; the smallest of them
	// is the one with the least RAM, even though it has the most CPU.
	_, _, err := testutil.Exec(t, env,
		"cluster", "create",
		"--name", "my-cluster",
		"--cloud-provider", "aws",
		"--cloud-region", "us-east-1",
		"--cpu", "3",
	)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "smallest package that fits: huge (cpu=8 ram=8GiB)\n")
}

func TestCreateCluster_PackageByResourcesNoMatchNothingBigEnough(t *testing.T) {
	env := testutil.NewTestEnv(t)

	pkg := func(name, cpu, ram string) *bookingv1.Package {
		return &bookingv1.Package{
			Id:                    "pkg-" + name,
			Name:                  name,
			ResourceConfiguration: &bookingv1.ResourceConfiguration{Cpu: cpu, Ram: ram, Disk: "32Gi"},
		}
	}
	env.BookingServer.ListPackagesCalls.Returns(&bookingv1.ListPackagesResponse{
		Items: []*bookingv1.Package{
			pkg("small", "1000m", "4Gi"),
			pkg("large", "4000m", "16Gi"),
			pkg("medium", "2000m", "8Gi"),
		},
	}, nil)

	_, _, err := testutil.Exec(t, env,
		"cluster", "create",
		"--name", "my-cluster",
		"--cloud-provider", "aws",
		"--cloud-region", "us-east-1",
		"--cpu", "8",
		"--ram", "64Gi",
	)
	require.Error(t, err)
	assert.Equal(t, `no package found matching cpu="8" ram="64GiB"
closest available packages:
  NAME     CPU   RAM     DISK
  large    4     16GiB   32GiB
  medium   2     8GiB    32GiB
  small    1     4GiB    32GiB
use 'package list' to see all available packages`, err.Error())
}

func TestCreateCluster_PackageByResourcesNoMatchWithGPU(t *testing.T) {
	env := testutil.NewTestEnv(t)

	pkg := func(name, cpu, ram, gpu string) *bookingv1.Package {
		return &bookingv1.Package{
			Id:                    "pkg-" + name,
			Name:                  name,
			ResourceConfiguration: &bookingv1.ResourceConfiguration{Cpu: cpu, Ram: ram, Gpu: &gpu, Disk: "128Gi"},
		}
	}
	env.BookingServer.ListPackagesCalls.Returns(&bookingv1.ListPackagesResponse{
		Items: []*bookingv1.Package{
			pkg("ax4", "4000m", "16Gi", "1000m"),
			pkg("ax5", "8000m", "32Gi", "1000m"),
			pkg("ax-big", "8000m", "64Gi", "2000m"),
		},
	}, nil)

	_, _, err := testutil.Exec(t, env,
		"cluster", "create",
		"--name", "my-cluster",
		"--cloud-provider", "aws",
		"--cloud-region", "us-east-1",
		"--cpu", "4",
		"--ram", "32Gi",
		"--gpu", "2",
	)
	require.Error(t, err)
	assert.Equal(t, `no package found matching cpu="4" ram="32GiB" gpu="2"
smallest package that fits: ax-big (cpu=8 ram=64GiB gpu=2)
closest available packages:
  NAME     CPU   RAM     GPU   DISK
  ax-big   8     64GiB   2     128GiB
  ax4      4     16GiB   1     128GiB
  ax5      8     32GiB   1     128GiB
use 'package list' to see all available packages`, err.Error())

	req, ok := env.BookingServer.ListPackagesCalls.Last()
	require.True(t, ok)
	assert.True(t, req.GetGpu())
}

func TestCreateCluster_PackageByResourcesNoMatchNoSuggestions(t *testing.T) {
	env := testutil.NewTestEnv(t)

	pkg := func(name, cpu, ram string) *bookingv1.Package {
		return &bookingv1.Package{
			Id:                    "pkg-" + name,
			Name:                  name,
			ResourceConfiguration: &bookingv1.ResourceConfiguration{Cpu: cpu, Ram: ram, Disk: "32Gi"},
		}
	}
	env.BookingServer.ListPackagesCalls.Returns(&bookingv1.ListPackagesResponse{
		Items: []*bookingv1.Package{
			pkg("small", "1000m", "4Gi"),
			pkg("large", "4000m", "16Gi"),
		},
	}, nil)

	// No package has a GPU, so none can be suggested for a GPU request.
	_, _, err := testutil.Exec(t, env,
		"cluster", "create",
		"--name", "my-cluster",
		"--cloud-provider", "aws",
		"--cloud-region", "us-east-1",
		"--cpu", "4",
		"--ram", "16Gi",
		"--gpu", "1",
	)
	require.Error(t, err)
	assert.Equal(t, `no package found matching cpu="4" ram="16GiB" gpu="1"; use 'package list' to see available packages`, err.Error())
	assert.Equal(t, 0, env.Server.CreateClusterCalls.Count())
}

func TestCreateCluster_PackageByResourcesNoMatchSkipsPackageWithoutResources(t *testing.T) {
	env := testutil.NewTestEnv(t)

	env.BookingServer.ListPackagesCalls.Returns(&bookingv1.ListPackagesResponse{
		Items: []*bookingv1.Package{
			{Id: "pkg-bare", Name: "bare"},
			{
				Id:                    "pkg-small",
				Name:                  "small",
				ResourceConfiguration: &bookingv1.ResourceConfiguration{Cpu: "1000m", Ram: "4Gi", Disk: "32Gi"},
			},
		},
	}, nil)

	_, _, err := testutil.Exec(t, env,
		"cluster", "create",
		"--name", "my-cluster",
		"--cloud-provider", "aws",
		"--cloud-region", "us-east-1",
		"--cpu", "2",
		"--ram", "8Gi",
	)
	require.Error(t, err)
	assert.Equal(t, `no package found matching cpu="2" ram="8GiB"
closest available packages:
  NAME    CPU   RAM    DISK
  small   1     4GiB   32GiB
use 'package list' to see all available packages`, err.Error())
}

func TestCreateCluster_PackageByResourcesNoMatchAllWithoutResources(t *testing.T) {
	env := testutil.NewTestEnv(t)

	env.BookingServer.ListPackagesCalls.Returns(&bookingv1.ListPackagesResponse{
		Items: []*bookingv1.Package{
			{Id: "pkg-a", Name: "a"},
			{Id: "pkg-b", Name: "b"},
		},
	}, nil)

	_, _, err := testutil.Exec(t, env,
		"cluster", "create",
		"--name", "my-cluster",
		"--cloud-provider", "aws",
		"--cloud-region", "us-east-1",
		"--cpu", "2",
	)
	require.Error(t, err)
	assert.Equal(t, `no package found matching cpu="2"; use 'package list' to see available packages`, err.Error())
}

func TestCreateCluster_PackageByResourcesNegativeCPU(t *testing.T) {
	env := testutil.NewTestEnv(t)

	_, _, err := testutil.Exec(t, env,
		"cluster", "create",
		"--name", "my-cluster",
		"--cloud-provider", "aws",
		"--cloud-region", "us-east-1",
		"--cpu=-1",
		"--ram", "8Gi",
	)
	require.Error(t, err)
	assert.Contains(t, err.Error(), `"-1" must not be negative`)
	assert.Equal(t, 0, env.BookingServer.ListPackagesCalls.Count())
}

func TestCreateCluster_PackageByResourcesNoMatchLimitsSuggestions(t *testing.T) {
	env := testutil.NewTestEnv(t)

	var items []*bookingv1.Package
	for i := 1; i <= 8; i++ {
		items = append(items, &bookingv1.Package{
			Id:                    fmt.Sprintf("pkg-%d", i),
			Name:                  fmt.Sprintf("pkg-%d", i),
			ResourceConfiguration: &bookingv1.ResourceConfiguration{Cpu: fmt.Sprintf("%d", i), Ram: fmt.Sprintf("%dGiB", 4*i), Disk: "32GiB"},
		})
	}

	env.BookingServer.ListPackagesCalls.Returns(&bookingv1.ListPackagesResponse{Items: items}, nil)

	_, _, err := testutil.Exec(t, env,
		"cluster", "create",
		"--name", "my-cluster",
		"--cloud-provider", "aws",
		"--cloud-region", "us-east-1",
		"--cpu", "3",
		"--ram", "4GiB",
	)
	require.Error(t, err)
	// pkg-1 to pkg-3 tie on distance, so they are ordered by RAM; pkg-3 is
	// the smallest fit and comes first. pkg-6 to pkg-8 are cut off.
	assert.Equal(t, `no package found matching cpu="3" ram="4GiB"
smallest package that fits: pkg-3 (cpu=3 ram=12GiB)
closest available packages:
  NAME    CPU   RAM     DISK
  pkg-3   3     12GiB   32GiB
  pkg-1   1     4GiB    32GiB
  pkg-2   2     8GiB    32GiB
  pkg-4   4     16GiB   32GiB
  pkg-5   5     20GiB   32GiB
use 'package list' to see all available packages`, err.Error())
}

func TestCreateCluster_PackageByResourcesExcludesMultiAZ(t *testing.T) {
	env := testutil.NewTestEnv(t)

	env.BookingServer.ListPackagesCalls.Returns(&bookingv1.ListPackagesResponse{
		Items: []*bookingv1.Package{
			{Id: "pkg-gpx1", Name: "gpx1", ResourceConfiguration: &bookingv1.ResourceConfiguration{Cpu: "500m", Ram: "2Gi"}},
		},
	}, nil)
	env.Server.CreateClusterCalls.Returns(&clusterv1.CreateClusterResponse{
		Cluster: &clusterv1.Cluster{Id: "cluster-gpx1"},
	}, nil)

	_, _, err := testutil.Exec(t, env,
		"cluster", "create",
		"--name", "my-cluster",
		"--cloud-provider", "aws",
		"--cloud-region", "eu-central-1",
		"--cpu", "0.5",
		"--ram", "2Gi",
	)
	require.NoError(t, err)

	listReq, ok := env.BookingServer.ListPackagesCalls.Last()
	require.True(t, ok)
	require.NotNil(t, listReq.MultiAz, "multi-AZ packages must be excluded without --multi-az")
	assert.False(t, *listReq.MultiAz)

	req, ok := env.Server.CreateClusterCalls.Last()
	require.True(t, ok)
	assert.Equal(t, "pkg-gpx1", req.GetCluster().GetConfiguration().GetPackageId())
}

func TestCreateCluster_PackageByResourcesAmbiguous(t *testing.T) {
	env := testutil.NewTestEnv(t)

	env.BookingServer.ListPackagesCalls.Returns(&bookingv1.ListPackagesResponse{
		Items: []*bookingv1.Package{
			{
				Id:   "pkg-a",
				Name: "starter-a",
				Tier: bookingv1.PackageTier_PACKAGE_TIER_STANDARD,
				ResourceConfiguration: &bookingv1.ResourceConfiguration{
					Cpu: "1000m",
				},
			},
			{
				Id:   "pkg-b",
				Name: "starter-b",
				Tier: bookingv1.PackageTier_PACKAGE_TIER_STANDARD,
				ResourceConfiguration: &bookingv1.ResourceConfiguration{
					Cpu: "1000m",
				},
			},
		},
	}, nil)

	_, _, err := testutil.Exec(t, env,
		"cluster", "create",
		"--name", "my-cluster",
		"--cloud-provider", "aws",
		"--cloud-region", "us-east-1",
		"--cpu", "1000m",
	)
	require.Error(t, err)
	assert.Equal(t, `multiple packages match cpu="1": starter-a (id=pkg-a tier=STANDARD multi-az=no), starter-b (id=pkg-b tier=STANDARD multi-az=no); use --package with a package ID to pick one`, err.Error())
}

func TestCreateCluster_NoPackageOrResources(t *testing.T) {
	env := testutil.NewTestEnv(t)

	_, _, err := testutil.Exec(t, env,
		"cluster", "create",
		"--name", "my-cluster",
		"--cloud-provider", "aws",
		"--cloud-region", "us-east-1",
	)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "--package")
}

func TestCreateCluster_AdditionalDisk(t *testing.T) {
	env := testutil.NewTestEnv(t)

	env.BookingServer.GetPackageCalls.Returns(&bookingv1.GetPackageResponse{
		Package: &bookingv1.Package{
			Id:   "pkg-100gib",
			Name: "starter",
			ResourceConfiguration: &bookingv1.ResourceConfiguration{
				Cpu:  "1000m",
				Ram:  "1GiB",
				Disk: "100GiB",
			},
		},
	}, nil)
	env.Server.CreateClusterCalls.Returns(&clusterv1.CreateClusterResponse{
		Cluster: &clusterv1.Cluster{Id: "cluster-extra-disk"},
	}, nil)

	_, _, err := testutil.Exec(t, env,
		"cluster", "create",
		"--name", "my-cluster",
		"--cloud-provider", "aws",
		"--cloud-region", "us-east-1",
		"--package", "550e8400-e29b-41d4-a716-446655440000",
		"--disk", "200GiB",
	)
	require.NoError(t, err)

	req, ok := env.Server.CreateClusterCalls.Last()
	require.True(t, ok)
	assert.Equal(t, uint32(100), req.GetCluster().GetConfiguration().GetAdditionalResources().GetDisk())
}

func TestCreateCluster_DiskEqualToPackage(t *testing.T) {
	env := testutil.NewTestEnv(t)

	env.BookingServer.GetPackageCalls.Returns(&bookingv1.GetPackageResponse{
		Package: &bookingv1.Package{
			Id:   "pkg-100gib",
			Name: "starter",
			ResourceConfiguration: &bookingv1.ResourceConfiguration{
				Cpu:  "1000m",
				Ram:  "1GiB",
				Disk: "100GiB",
			},
		},
	}, nil)
	env.Server.CreateClusterCalls.Returns(&clusterv1.CreateClusterResponse{
		Cluster: &clusterv1.Cluster{Id: "cluster-same-disk"},
	}, nil)

	_, _, err := testutil.Exec(t, env,
		"cluster", "create",
		"--name", "my-cluster",
		"--cloud-provider", "aws",
		"--cloud-region", "us-east-1",
		"--package", "550e8400-e29b-41d4-a716-446655440000",
		"--disk", "100GiB",
	)
	require.NoError(t, err)

	req, ok := env.Server.CreateClusterCalls.Last()
	require.True(t, ok)
	assert.Nil(t, req.GetCluster().GetConfiguration().GetAdditionalResources(), "no additional disk when requested == package disk")
}

func TestCreateCluster_PackageByMultiAZ(t *testing.T) {
	env := testutil.NewTestEnv(t)

	env.BookingServer.ListPackagesCalls.Returns(&bookingv1.ListPackagesResponse{
		Items: []*bookingv1.Package{
			{
				Id:   "pkg-multiaz",
				Name: "multiaz-starter",
				ResourceConfiguration: &bookingv1.ResourceConfiguration{
					Cpu: "1000m",
				},
				MultiAz: true,
			},
		},
	}, nil)
	env.Server.CreateClusterCalls.Returns(&clusterv1.CreateClusterResponse{
		Cluster: &clusterv1.Cluster{Id: "cluster-multiaz"},
	}, nil)

	_, _, err := testutil.Exec(t, env,
		"cluster", "create",
		"--name", "my-cluster",
		"--cloud-provider", "aws",
		"--cloud-region", "us-east-1",
		"--cpu", "1000m",
		"--multi-az",
	)
	require.NoError(t, err)

	req, ok := env.Server.CreateClusterCalls.Last()
	require.True(t, ok)
	assert.Equal(t, "pkg-multiaz", req.GetCluster().GetConfiguration().GetPackageId())
}

func TestCreateCluster_MultiAZAloneRequiresResourceFlag(t *testing.T) {
	env := testutil.NewTestEnv(t)

	_, _, err := testutil.Exec(t, env,
		"cluster", "create",
		"--name", "my-cluster",
		"--cloud-provider", "aws",
		"--cloud-region", "us-east-1",
		"--multi-az",
	)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "--package")
}

func TestCreateCluster_PackageByResourcesWithGPU(t *testing.T) {
	tests := []struct {
		name   string
		gpuArg string
	}{
		{name: "integer input", gpuArg: "1"},
		{name: "millicore passthrough", gpuArg: "1000m"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			env := testutil.NewTestEnv(t)

			gpuValue := "1000m"
			env.BookingServer.ListPackagesCalls.Returns(&bookingv1.ListPackagesResponse{
				Items: []*bookingv1.Package{
					{
						Id:   "pkg-gpu-1",
						Name: "gpu-starter",
						ResourceConfiguration: &bookingv1.ResourceConfiguration{
							Cpu:  "1000m",
							Ram:  "8GiB",
							Disk: "100GiB",
							Gpu:  &gpuValue,
						},
					},
				},
			}, nil)
			env.Server.CreateClusterCalls.Returns(&clusterv1.CreateClusterResponse{
				Cluster: &clusterv1.Cluster{Id: "cluster-gpu"},
			}, nil)

			_, _, err := testutil.Exec(t, env,
				"cluster", "create",
				"--name", "my-gpu-cluster",
				"--cloud-provider", "aws",
				"--cloud-region", "us-east-1",
				"--cpu", "1000m",
				"--ram", "8GiB",
				"--gpu", tt.gpuArg,
			)
			require.NoError(t, err)

			req, ok := env.Server.CreateClusterCalls.Last()
			require.True(t, ok)
			assert.Equal(t, "pkg-gpu-1", req.GetCluster().GetConfiguration().GetPackageId())

			listReq, ok := env.BookingServer.ListPackagesCalls.Last()
			require.True(t, ok)
			assert.NotNil(t, listReq.Gpu)
			assert.True(t, *listReq.Gpu, "ListPackagesRequest.Gpu should be true when --gpu is provided")
		})
	}
}

func TestCreateCluster_NoGPUExcludesGPUPackages(t *testing.T) {
	env := testutil.NewTestEnv(t)

	env.BookingServer.ListPackagesCalls.Returns(&bookingv1.ListPackagesResponse{
		Items: []*bookingv1.Package{
			{
				Id:   "pkg-no-gpu",
				Name: "starter",
				ResourceConfiguration: &bookingv1.ResourceConfiguration{
					Cpu:  "1000m",
					Ram:  "1GiB",
					Disk: "100GiB",
				},
			},
		},
	}, nil)
	env.Server.CreateClusterCalls.Returns(&clusterv1.CreateClusterResponse{
		Cluster: &clusterv1.Cluster{Id: "cluster-no-gpu"},
	}, nil)

	_, _, err := testutil.Exec(t, env,
		"cluster", "create",
		"--name", "my-cluster",
		"--cloud-provider", "aws",
		"--cloud-region", "us-east-1",
		"--cpu", "1000m",
	)
	require.NoError(t, err)

	listReq, ok := env.BookingServer.ListPackagesCalls.Last()
	require.True(t, ok)
	assert.NotNil(t, listReq.Gpu)
	assert.False(t, *listReq.Gpu, "ListPackagesRequest.Gpu should be false when --gpu is not provided")
	assert.Nil(t, listReq.MinResources, "MinResources should be nil when --gpu is not provided")
}

func TestCreateCluster_WithDiskPerformance(t *testing.T) {
	env := testutil.NewTestEnv(t)

	env.Server.CreateClusterCalls.Returns(&clusterv1.CreateClusterResponse{
		Cluster: &clusterv1.Cluster{Id: "cluster-perf"},
	}, nil)

	_, _, err := testutil.Exec(t, env,
		"cluster", "create",
		"--name", "my-cluster",
		"--cloud-provider", "aws",
		"--cloud-region", "us-east-1",
		"--package", "00000000-0000-0000-0000-000000000001",
		"--disk-performance", "balanced",
	)
	require.NoError(t, err)

	req, ok := env.Server.CreateClusterCalls.Last()
	require.True(t, ok)
	assert.Equal(t, commonv1.StorageTierType_STORAGE_TIER_TYPE_BALANCED, req.GetCluster().GetConfiguration().GetClusterStorageConfiguration().GetStorageTierType())
}

func TestCreateCluster_InvalidDiskPerformance(t *testing.T) {
	env := testutil.NewTestEnv(t)

	_, _, err := testutil.Exec(t, env,
		"cluster", "create",
		"--name", "my-cluster",
		"--cloud-provider", "aws",
		"--cloud-region", "us-east-1",
		"--package", "00000000-0000-0000-0000-000000000001",
		"--disk-performance", "ultra",
	)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "ultra")
}

func TestCreateCluster_ExplicitNameSkipsSuggest(t *testing.T) {
	env := testutil.NewTestEnv(t)

	env.Server.SuggestClusterNameCalls.Returns(&clusterv1.SuggestClusterNameResponse{Name: "should-not-use"}, nil)
	env.Server.CreateClusterCalls.Always(func(_ context.Context, req *clusterv1.CreateClusterRequest) (*clusterv1.CreateClusterResponse, error) {
		return &clusterv1.CreateClusterResponse{
			Cluster: &clusterv1.Cluster{Id: "cluster-named", Name: req.GetCluster().GetName()},
		}, nil
	})

	_, _, err := testutil.Exec(t, env,
		"cluster", "create",
		"--name", "my-cluster",
		"--cloud-provider", "aws",
		"--cloud-region", "us-east-1",
		"--package", "00000000-0000-0000-0000-000000000001",
	)
	require.NoError(t, err)
	assert.Equal(t, 0, env.Server.SuggestClusterNameCalls.Count(), "SuggestClusterName should not be called when --name is provided")
}

func TestCreateCluster_WithReplicationFactor(t *testing.T) {
	env := testutil.NewTestEnv(t)

	env.Server.CreateClusterCalls.Returns(&clusterv1.CreateClusterResponse{
		Cluster: &clusterv1.Cluster{Id: "cluster-rf"},
	}, nil)

	_, _, err := testutil.Exec(t, env,
		"cluster", "create",
		"--name", "my-cluster",
		"--cloud-provider", "aws",
		"--cloud-region", "us-east-1",
		"--package", "00000000-0000-0000-0000-000000000001",
		"--replication-factor", "3",
	)
	require.NoError(t, err)

	req, ok := env.Server.CreateClusterCalls.Last()
	require.True(t, ok)
	rf := req.GetCluster().GetConfiguration().GetDatabaseConfiguration().GetCollection().GetReplicationFactor()
	assert.Equal(t, uint32(3), rf)
}

func TestCreateCluster_WithWriteConsistencyFactor(t *testing.T) {
	env := testutil.NewTestEnv(t)

	env.Server.CreateClusterCalls.Returns(&clusterv1.CreateClusterResponse{
		Cluster: &clusterv1.Cluster{Id: "cluster-wcf"},
	}, nil)

	_, _, err := testutil.Exec(t, env,
		"cluster", "create",
		"--name", "my-cluster",
		"--cloud-provider", "aws",
		"--cloud-region", "us-east-1",
		"--package", "00000000-0000-0000-0000-000000000001",
		"--write-consistency-factor", "2",
	)
	require.NoError(t, err)

	req, ok := env.Server.CreateClusterCalls.Last()
	require.True(t, ok)
	wcf := req.GetCluster().GetConfiguration().GetDatabaseConfiguration().GetCollection().GetWriteConsistencyFactor()
	assert.Equal(t, int32(2), wcf)
}

func TestCreateCluster_WithOptimizerCPUBudget(t *testing.T) {
	env := testutil.NewTestEnv(t)

	env.Server.CreateClusterCalls.Returns(&clusterv1.CreateClusterResponse{
		Cluster: &clusterv1.Cluster{Id: "cluster-ocb"},
	}, nil)

	_, _, err := testutil.Exec(t, env,
		"cluster", "create",
		"--name", "my-cluster",
		"--cloud-provider", "aws",
		"--cloud-region", "us-east-1",
		"--package", "00000000-0000-0000-0000-000000000001",
		"--optimizer-cpu-budget", "4",
	)
	require.NoError(t, err)

	req, ok := env.Server.CreateClusterCalls.Last()
	require.True(t, ok)
	budget := req.GetCluster().GetConfiguration().GetDatabaseConfiguration().GetStorage().GetPerformance().GetOptimizerCpuBudget()
	assert.Equal(t, int32(4), budget)
}

func TestCreateCluster_WithAllDBConfigFlags(t *testing.T) {
	env := testutil.NewTestEnv(t)

	env.Server.CreateClusterCalls.Returns(&clusterv1.CreateClusterResponse{
		Cluster: &clusterv1.Cluster{Id: "cluster-alldb"},
	}, nil)

	_, _, err := testutil.Exec(t, env,
		"cluster", "create",
		"--name", "my-cluster",
		"--cloud-provider", "aws",
		"--cloud-region", "us-east-1",
		"--package", "00000000-0000-0000-0000-000000000001",
		"--replication-factor", "3",
		"--write-consistency-factor", "2",
		"--optimizer-cpu-budget", "-1",
	)
	require.NoError(t, err)

	req, ok := env.Server.CreateClusterCalls.Last()
	require.True(t, ok)
	dbCfg := req.GetCluster().GetConfiguration().GetDatabaseConfiguration()
	assert.Equal(t, uint32(3), dbCfg.GetCollection().GetReplicationFactor())
	assert.Equal(t, int32(2), dbCfg.GetCollection().GetWriteConsistencyFactor())
	assert.Equal(t, int32(-1), dbCfg.GetStorage().GetPerformance().GetOptimizerCpuBudget())
}

func TestCreateCluster_WithAllowedIPs(t *testing.T) {
	env := testutil.NewTestEnv(t)

	env.Server.CreateClusterCalls.Returns(&clusterv1.CreateClusterResponse{
		Cluster: &clusterv1.Cluster{Id: "cluster-ips"},
	}, nil)

	_, _, err := testutil.Exec(t, env,
		"cluster", "create",
		"--name", "my-cluster",
		"--cloud-provider", "aws",
		"--cloud-region", "us-east-1",
		"--package", "00000000-0000-0000-0000-000000000001",
		"--allowed-ip", "10.0.0.0/8",
		"--allowed-ip", "172.16.0.0/12",
	)
	require.NoError(t, err)

	req, ok := env.Server.CreateClusterCalls.Last()
	require.True(t, ok)
	ips := req.GetCluster().GetConfiguration().GetAllowedIpSourceRanges()
	assert.Equal(t, []string{"10.0.0.0/8", "172.16.0.0/12"}, ips)
}

func TestCreateCluster_WithRestartMode(t *testing.T) {
	env := testutil.NewTestEnv(t)

	env.Server.CreateClusterCalls.Returns(&clusterv1.CreateClusterResponse{
		Cluster: &clusterv1.Cluster{Id: "cluster-rm"},
	}, nil)

	_, _, err := testutil.Exec(t, env,
		"cluster", "create",
		"--name", "my-cluster",
		"--cloud-provider", "aws",
		"--cloud-region", "us-east-1",
		"--package", "00000000-0000-0000-0000-000000000001",
		"--restart-mode", "parallel",
	)
	require.NoError(t, err)

	req, ok := env.Server.CreateClusterCalls.Last()
	require.True(t, ok)
	rp := req.GetCluster().GetConfiguration().GetRestartPolicy()
	assert.Equal(t, clusterv1.ClusterConfigurationRestartPolicy_CLUSTER_CONFIGURATION_RESTART_POLICY_PARALLEL, rp)
}

func TestCreateCluster_WithRebalanceStrategy(t *testing.T) {
	env := testutil.NewTestEnv(t)

	env.Server.CreateClusterCalls.Returns(&clusterv1.CreateClusterResponse{
		Cluster: &clusterv1.Cluster{Id: "cluster-rs"},
	}, nil)

	_, _, err := testutil.Exec(t, env,
		"cluster", "create",
		"--name", "my-cluster",
		"--cloud-provider", "aws",
		"--cloud-region", "us-east-1",
		"--package", "00000000-0000-0000-0000-000000000001",
		"--rebalance-strategy", "by-count-and-size",
	)
	require.NoError(t, err)

	req, ok := env.Server.CreateClusterCalls.Last()
	require.True(t, ok)
	rs := req.GetCluster().GetConfiguration().GetRebalanceStrategy()
	assert.Equal(t, clusterv1.ClusterConfigurationRebalanceStrategy_CLUSTER_CONFIGURATION_REBALANCE_STRATEGY_BY_COUNT_AND_SIZE, rs)
}

func TestCreateCluster_InvalidRestartMode(t *testing.T) {
	env := testutil.NewTestEnv(t)

	_, _, err := testutil.Exec(t, env,
		"cluster", "create",
		"--name", "my-cluster",
		"--cloud-provider", "aws",
		"--cloud-region", "us-east-1",
		"--package", "00000000-0000-0000-0000-000000000001",
		"--restart-mode", "invalid",
	)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "invalid restart mode")
}

func TestCreateCluster_InvalidRebalanceStrategy(t *testing.T) {
	env := testutil.NewTestEnv(t)

	_, _, err := testutil.Exec(t, env,
		"cluster", "create",
		"--name", "my-cluster",
		"--cloud-provider", "aws",
		"--cloud-region", "us-east-1",
		"--package", "00000000-0000-0000-0000-000000000001",
		"--rebalance-strategy", "invalid",
	)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "invalid rebalance strategy")
}

func TestCreateCluster_HybridKubernetesPlacement(t *testing.T) {
	env := testutil.NewTestEnv(t)

	env.Server.CreateClusterCalls.Returns(&clusterv1.CreateClusterResponse{
		Cluster: &clusterv1.Cluster{Id: "hybrid-placement"},
	}, nil)

	_, _, err := testutil.Exec(t, env,
		"cluster", "create",
		"--name", "my-hybrid",
		"--cloud-provider", "hybrid",
		"--cloud-region", "00000000-0000-0000-0000-000000000099",
		"--package", "00000000-0000-0000-0000-000000000001",
		"--service-type", "load-balancer",
		"--node-selector", "disktype=ssd",
		"--node-selector", "zone=us-east",
		"--toleration", "dedicated=qdrant:NoSchedule",
		"--toleration", "node.kubernetes.io/not-ready:Exists:NoExecute",
		"--topology-spread-constraint", "topology.kubernetes.io/zone:1:do-not-schedule",
		"--annotation", "prometheus.io/scrape=true",
		"--pod-label", "app=qdrant",
		"--service-annotation", "service.beta.kubernetes.io/aws-load-balancer-type=nlb",
	)
	require.NoError(t, err)

	req, ok := env.Server.CreateClusterCalls.Last()
	require.True(t, ok)
	cfg := req.GetCluster().GetConfiguration()

	assert.Equal(t, clusterv1.ClusterServiceType_CLUSTER_SERVICE_TYPE_LOAD_BALANCER, cfg.GetServiceType())

	nodeSelectors := make(map[string]string)
	for _, kv := range cfg.GetNodeSelector() {
		nodeSelectors[kv.GetKey()] = kv.GetValue()
	}

	assert.Equal(t, map[string]string{"disktype": "ssd", "zone": "us-east"}, nodeSelectors)

	require.Len(t, cfg.GetTolerations(), 2)
	assert.Equal(t, "dedicated", cfg.GetTolerations()[0].GetKey())
	assert.Equal(t, "qdrant", cfg.GetTolerations()[0].GetValue())
	assert.Equal(t, clusterv1.TolerationEffect_TOLERATION_EFFECT_NO_SCHEDULE, cfg.GetTolerations()[0].GetEffect())
	assert.Equal(t, "node.kubernetes.io/not-ready", cfg.GetTolerations()[1].GetKey())
	assert.Equal(t, clusterv1.TolerationOperator_TOLERATION_OPERATOR_EXISTS, cfg.GetTolerations()[1].GetOperator())
	assert.Equal(t, clusterv1.TolerationEffect_TOLERATION_EFFECT_NO_EXECUTE, cfg.GetTolerations()[1].GetEffect())

	require.Len(t, cfg.GetTopologySpreadConstraints(), 1)
	assert.Equal(t, "topology.kubernetes.io/zone", cfg.GetTopologySpreadConstraints()[0].GetTopologyKey())
	assert.Equal(t, int32(1), cfg.GetTopologySpreadConstraints()[0].GetMaxSkew())

	annotations := make(map[string]string)
	for _, kv := range cfg.GetAnnotations() {
		annotations[kv.GetKey()] = kv.GetValue()
	}

	assert.Equal(t, map[string]string{"prometheus.io/scrape": "true"}, annotations)

	podLabels := make(map[string]string)
	for _, kv := range cfg.GetPodLabels() {
		podLabels[kv.GetKey()] = kv.GetValue()
	}

	assert.Equal(t, map[string]string{"app": "qdrant"}, podLabels)

	svcAnnotations := make(map[string]string)
	for _, kv := range cfg.GetServiceAnnotations() {
		svcAnnotations[kv.GetKey()] = kv.GetValue()
	}

	assert.Equal(t, map[string]string{"service.beta.kubernetes.io/aws-load-balancer-type": "nlb"}, svcAnnotations)
}

func TestCreateCluster_HybridResourceReservation(t *testing.T) {
	env := testutil.NewTestEnv(t)

	env.Server.CreateClusterCalls.Returns(&clusterv1.CreateClusterResponse{
		Cluster: &clusterv1.Cluster{Id: "hybrid-reservation"},
	}, nil)

	_, _, err := testutil.Exec(t, env,
		"cluster", "create",
		"--name", "my-hybrid",
		"--cloud-provider", "hybrid",
		"--cloud-region", "00000000-0000-0000-0000-000000000099",
		"--package", "00000000-0000-0000-0000-000000000001",
		"--reserved-cpu-percentage", "30",
		"--reserved-memory-percentage", "25",
	)
	require.NoError(t, err)

	req, ok := env.Server.CreateClusterCalls.Last()
	require.True(t, ok)
	cfg := req.GetCluster().GetConfiguration()
	assert.Equal(t, uint32(30), cfg.GetReservedCpuPercentage())
	assert.Equal(t, uint32(25), cfg.GetReservedMemoryPercentage())
}

func TestCreateCluster_StorageClasses(t *testing.T) {
	env := testutil.NewTestEnv(t)

	env.Server.CreateClusterCalls.Returns(&clusterv1.CreateClusterResponse{
		Cluster: &clusterv1.Cluster{Id: "hybrid-storage"},
	}, nil)

	_, _, err := testutil.Exec(t, env,
		"cluster", "create",
		"--name", "my-hybrid",
		"--cloud-provider", "hybrid",
		"--cloud-region", "00000000-0000-0000-0000-000000000099",
		"--package", "00000000-0000-0000-0000-000000000001",
		"--database-storage-class", "fast-nvme",
		"--snapshot-storage-class", "standard",
		"--volume-snapshot-class", "csi-snapclass",
		"--volume-attributes-class", "iops-class",
	)
	require.NoError(t, err)

	req, ok := env.Server.CreateClusterCalls.Last()
	require.True(t, ok)
	sc := req.GetCluster().GetConfiguration().GetClusterStorageConfiguration()
	assert.Equal(t, "fast-nvme", sc.GetDatabaseStorageClass())
	assert.Equal(t, "standard", sc.GetSnapshotStorageClass())
	assert.Equal(t, "csi-snapclass", sc.GetVolumeSnapshotClass())
	assert.Equal(t, "iops-class", sc.GetVolumeAttributesClass())
}

func TestCreateCluster_DBService(t *testing.T) {
	env := testutil.NewTestEnv(t)

	env.Server.CreateClusterCalls.Returns(&clusterv1.CreateClusterResponse{
		Cluster: &clusterv1.Cluster{Id: "hybrid-service"},
	}, nil)

	_, _, err := testutil.Exec(t, env,
		"cluster", "create",
		"--name", "my-hybrid",
		"--cloud-provider", "hybrid",
		"--cloud-region", "00000000-0000-0000-0000-000000000099",
		"--package", "00000000-0000-0000-0000-000000000001",
		"--enable-tls",
		"--api-key-secret", "my-secret:api-key",
		"--read-only-api-key-secret", "my-secret:ro-key",
		"--db-log-level", "warn",
	)
	require.NoError(t, err)

	req, ok := env.Server.CreateClusterCalls.Last()
	require.True(t, ok)
	dbCfg := req.GetCluster().GetConfiguration().GetDatabaseConfiguration()
	assert.True(t, dbCfg.GetService().GetEnableTls())
	assert.Equal(t, "my-secret", dbCfg.GetService().GetApiKey().GetName())
	assert.Equal(t, "api-key", dbCfg.GetService().GetApiKey().GetKey())
	assert.Equal(t, "my-secret", dbCfg.GetService().GetReadOnlyApiKey().GetName())
	assert.Equal(t, "ro-key", dbCfg.GetService().GetReadOnlyApiKey().GetKey())
	assert.Equal(t, clusterv1.DatabaseConfigurationLogLevel_DATABASE_CONFIGURATION_LOG_LEVEL_WARN, dbCfg.GetLogLevel())
}

func TestCreateCluster_TLSSecrets(t *testing.T) {
	env := testutil.NewTestEnv(t)

	env.Server.CreateClusterCalls.Returns(&clusterv1.CreateClusterResponse{
		Cluster: &clusterv1.Cluster{Id: "hybrid-tls"},
	}, nil)

	_, _, err := testutil.Exec(t, env,
		"cluster", "create",
		"--name", "my-hybrid",
		"--cloud-provider", "hybrid",
		"--cloud-region", "00000000-0000-0000-0000-000000000099",
		"--package", "00000000-0000-0000-0000-000000000001",
		"--tls-cert-secret", "tls-secret:tls.crt",
		"--tls-key-secret", "tls-secret:tls.key",
	)
	require.NoError(t, err)

	req, ok := env.Server.CreateClusterCalls.Last()
	require.True(t, ok)
	tls := req.GetCluster().GetConfiguration().GetDatabaseConfiguration().GetTls()
	assert.Equal(t, "tls-secret", tls.GetCert().GetName())
	assert.Equal(t, "tls.crt", tls.GetCert().GetKey())
	assert.Equal(t, "tls-secret", tls.GetKey().GetName())
	assert.Equal(t, "tls.key", tls.GetKey().GetKey())
}

func TestCreateCluster_AuditLogging(t *testing.T) {
	env := testutil.NewTestEnv(t)

	env.Server.CreateClusterCalls.Returns(&clusterv1.CreateClusterResponse{
		Cluster: &clusterv1.Cluster{Id: "cluster-audit"},
	}, nil)

	_, _, err := testutil.Exec(t, env,
		"cluster", "create",
		"--name", "my-cluster",
		"--cloud-provider", "aws",
		"--cloud-region", "us-east-1",
		"--package", "00000000-0000-0000-0000-000000000001",
		"--audit-logging",
		"--audit-log-rotation", "hourly",
		"--audit-log-max-files", "14",
		"--audit-log-trust-forwarded-headers",
		"--audit-log-output", "file-and-stdout",
	)
	require.NoError(t, err)

	req, ok := env.Server.CreateClusterCalls.Last()
	require.True(t, ok)
	al := req.GetCluster().GetConfiguration().GetDatabaseConfiguration().GetAuditLogging()
	assert.True(t, al.GetEnabled())
	assert.Equal(t, clusterv1.AuditLogRotation_AUDIT_LOG_ROTATION_HOURLY, al.GetRotation())
	assert.Equal(t, uint32(14), al.GetMaxLogFiles())
	assert.True(t, al.GetTrustForwardedHeaders())
	assert.Equal(t, clusterv1.AuditLogOutput_AUDIT_LOG_OUTPUT_FILE_AND_STDOUT, al.GetOutput())
}

func TestCreateCluster_AuditLogOutputUnsetWhenNotGiven(t *testing.T) {
	// Unset means file on the API side. Sending FILE instead would store a value
	// the user never chose.
	env := testutil.NewTestEnv(t)

	env.Server.CreateClusterCalls.Returns(&clusterv1.CreateClusterResponse{
		Cluster: &clusterv1.Cluster{Id: "cluster-audit"},
	}, nil)

	_, _, err := testutil.Exec(t, env,
		"cluster", "create",
		"--name", "my-cluster",
		"--cloud-provider", "aws",
		"--cloud-region", "us-east-1",
		"--package", "00000000-0000-0000-0000-000000000001",
		"--audit-logging",
	)
	require.NoError(t, err)

	req, ok := env.Server.CreateClusterCalls.Last()
	require.True(t, ok)
	assert.Nil(t, req.GetCluster().GetConfiguration().GetDatabaseConfiguration().GetAuditLogging().Output)
}

func TestCreateCluster_MiscFlags(t *testing.T) {
	env := testutil.NewTestEnv(t)

	env.Server.CreateClusterCalls.Returns(&clusterv1.CreateClusterResponse{
		Cluster: &clusterv1.Cluster{Id: "cluster-misc"},
	}, nil)

	_, _, err := testutil.Exec(t, env,
		"cluster", "create",
		"--name", "my-cluster",
		"--cloud-provider", "aws",
		"--cloud-region", "us-east-1",
		"--package", "00000000-0000-0000-0000-000000000001",
		"--cost-allocation-label", "team:platform",
		"--vectors-on-disk",
		"--version", "v1.13.0",
		"--nodes", "3",
	)
	require.NoError(t, err)

	req, ok := env.Server.CreateClusterCalls.Last()
	require.True(t, ok)
	cluster := req.GetCluster()
	assert.Equal(t, "team:platform", cluster.GetCostAllocationLabel())
	assert.True(t, cluster.GetConfiguration().GetDatabaseConfiguration().GetCollection().GetVectors().GetOnDisk())
	assert.Equal(t, "v1.13.0", cluster.GetConfiguration().GetVersion())
	assert.Equal(t, uint32(3), cluster.GetConfiguration().GetNumberOfNodes())
}

func TestCreateCluster_MissingPaymentMethod(t *testing.T) {
	env := testutil.NewTestEnv(t)

	env.Server.CreateClusterCalls.Always(func(ctx context.Context, _ *clusterv1.CreateClusterRequest) (*clusterv1.CreateClusterResponse, error) {
		return nil, testutil.InvalidPaymentDetailsError(ctx)
	})

	_, _, err := testutil.Exec(t, env,
		"cluster", "create",
		"--name", "my-cluster",
		"--cloud-provider", "aws",
		"--cloud-region", "us-east-1",
		"--package", "00000000-0000-0000-0000-000000000001",
	)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "failed to create cluster")
	assert.Equal(t, qcloudapi.ErrorCodeInvalidPaymentDetails, qcloudapi.ErrorCode(err))

	assert.Equal(t, "Failed to create cluster: payment details missing or outdated", cli.ErrorMessage(err))

	hint := cli.ErrorHint(err, env.State.Config.ConsoleURL(), env.State.Config.AccountID())
	assert.Contains(t, hint, "https://cloud.qdrant.io/accounts/test-account-id/billing/payments")
}
