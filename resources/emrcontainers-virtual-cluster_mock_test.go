package resources

import (
	"context"
	"testing"
	"time"

	"github.com/gotidy/ptr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/emrcontainers"
	emrcontainerstypes "github.com/aws/aws-sdk-go-v2/service/emrcontainers/types"
)

type mockEMRContainersVirtualClusterClient struct {
	mock.Mock
}

func (m *mockEMRContainersVirtualClusterClient) ListVirtualClusters(ctx context.Context,
	params *emrcontainers.ListVirtualClustersInput, _ ...func(*emrcontainers.Options),
) (*emrcontainers.ListVirtualClustersOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*emrcontainers.ListVirtualClustersOutput), args.Error(1)
}

func (m *mockEMRContainersVirtualClusterClient) DeleteVirtualCluster(ctx context.Context,
	params *emrcontainers.DeleteVirtualClusterInput, _ ...func(*emrcontainers.Options),
) (*emrcontainers.DeleteVirtualClusterOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*emrcontainers.DeleteVirtualClusterOutput), args.Error(1)
}

func Test_EMRContainersVirtualCluster_Properties(t *testing.T) {
	a := assert.New(t)
	now := time.Now().UTC().Truncate(time.Second)

	r := &EMRContainersVirtualCluster{
		ID:        ptr.String("ecvc-id"),
		ARN:       ptr.String("ecvc-arn"),
		Name:      ptr.String("ecvc-name"),
		State:     "ecvc-state",
		CreatedAt: &now,
		Tags:      map[string]string{"ecvc-tag": "ecvc-tag-value"},
	}

	props := r.Properties()

	a.Equal("ecvc-id", props.Get("ID"))
	a.Equal("ecvc-arn", props.Get("ARN"))
	a.Equal("ecvc-name", props.Get("Name"))
	a.Equal("ecvc-state", props.Get("State"))
	a.Equal(now.Format(time.RFC3339), props.Get("CreatedAt"))
	a.Equal("ecvc-tag-value", props.Get("tag:ecvc-tag"))
}

func Test_EMRContainersVirtualCluster_String(t *testing.T) {
	a := assert.New(t)

	r := &EMRContainersVirtualCluster{
		Name: ptr.String("ecvc-name-string"),
	}

	a.Equal("ecvc-name-string", r.String())
}

func Test_EMRContainersVirtualCluster_Filter_NotFiltered(t *testing.T) {
	a := assert.New(t)

	r := &EMRContainersVirtualCluster{
		State: string(emrcontainerstypes.VirtualClusterStateRunning),
	}

	err := r.Filter()
	a.NoError(err)
}

func Test_EMRContainersVirtualCluster_Filter_Filtered1(t *testing.T) {
	a := assert.New(t)

	r := &EMRContainersVirtualCluster{
		State: string(emrcontainerstypes.VirtualClusterStateTerminated),
	}

	err := r.Filter()
	a.Error(err)
	a.Contains(err.Error(), "already terminated")
}

func Test_Mock_EMRContainersVirtualCluster_Remove(t *testing.T) {
	a := assert.New(t)

	mockSvc := new(mockEMRContainersVirtualClusterClient)

	r := &EMRContainersVirtualCluster{
		svc: mockSvc,
		ID:  ptr.String("ecvc-id-remove"),
	}

	mockSvc.On("DeleteVirtualCluster", mock.Anything, &emrcontainers.DeleteVirtualClusterInput{
		Id: ptr.String("ecvc-id-remove"),
	}).Return(&emrcontainers.DeleteVirtualClusterOutput{}, nil).Once()

	err := r.Remove(context.TODO())
	a.NoError(err)
	mockSvc.AssertExpectations(t)
}

func Test_Mock_EMRContainersVirtualCluster_List(t *testing.T) {
	a := assert.New(t)
	tagKey := "ecvc-tag"
	tagValue := "ecvc-tag-value"
	now := time.Now().UTC().Truncate(time.Second)

	mockSvc := new(mockEMRContainersVirtualClusterClient)

	firstPage := mock.MatchedBy(func(in *emrcontainers.ListVirtualClustersInput) bool {
		return in.NextToken == nil
	})
	secondPage := mock.MatchedBy(func(in *emrcontainers.ListVirtualClustersInput) bool {
		return aws.ToString(in.NextToken) == "ecvc-page-2"
	})

	page1 := &emrcontainers.ListVirtualClustersOutput{
		VirtualClusters: []emrcontainerstypes.VirtualCluster{
			{
				Id:        ptr.String("ecvc-id-0"),
				Arn:       ptr.String("ecvc-arn-0"),
				Name:      ptr.String("ecvc-name-0"),
				State:     "ecvc-state-0",
				CreatedAt: &now,
				Tags:      map[string]string{tagKey: tagValue},
			},
		},
		NextToken: ptr.String("ecvc-page-2"),
	}
	mockSvc.On("ListVirtualClusters", mock.Anything, firstPage).Return(page1, nil).Once()

	page2 := &emrcontainers.ListVirtualClustersOutput{
		VirtualClusters: []emrcontainerstypes.VirtualCluster{
			{
				Id:        ptr.String("ecvc-id-1"),
				Arn:       ptr.String("ecvc-arn-1"),
				Name:      ptr.String("ecvc-name-1"),
				State:     "ecvc-state-1",
				CreatedAt: &now,
				Tags:      map[string]string{tagKey: tagValue},
			},
		},
	}
	mockSvc.On("ListVirtualClusters", mock.Anything, secondPage).Return(page2, nil).Once()

	lister := EMRContainersVirtualClusterLister{mockSvc: mockSvc}

	resources, err := lister.List(context.TODO(), testListerOpts)
	a.NoError(err)
	a.Len(resources, 2)

	r := resources[0].(*EMRContainersVirtualCluster)
	a.Equal("ecvc-id-0", aws.ToString(r.ID))
	a.Equal("ecvc-arn-0", aws.ToString(r.ARN))
	a.Equal("ecvc-name-0", aws.ToString(r.Name))
	a.Equal("ecvc-state-0", r.State)
	a.Equal(now, *r.CreatedAt)
	a.Equal(tagValue, r.Tags[tagKey])

	r = resources[1].(*EMRContainersVirtualCluster)
	a.Equal("ecvc-id-1", aws.ToString(r.ID))
	a.Equal("ecvc-arn-1", aws.ToString(r.ARN))
	a.Equal("ecvc-name-1", aws.ToString(r.Name))
	a.Equal("ecvc-state-1", r.State)
	a.Equal(now, *r.CreatedAt)
	a.Equal(tagValue, r.Tags[tagKey])

	mockSvc.AssertExpectations(t)
}
