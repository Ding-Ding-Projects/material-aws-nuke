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

type mockEMRContainersManagedEndpointClient struct {
	mock.Mock
}

func (m *mockEMRContainersManagedEndpointClient) ListVirtualClusters(ctx context.Context,
	params *emrcontainers.ListVirtualClustersInput, _ ...func(*emrcontainers.Options),
) (*emrcontainers.ListVirtualClustersOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*emrcontainers.ListVirtualClustersOutput), args.Error(1)
}

func (m *mockEMRContainersManagedEndpointClient) ListManagedEndpoints(ctx context.Context,
	params *emrcontainers.ListManagedEndpointsInput, _ ...func(*emrcontainers.Options),
) (*emrcontainers.ListManagedEndpointsOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*emrcontainers.ListManagedEndpointsOutput), args.Error(1)
}

func (m *mockEMRContainersManagedEndpointClient) DeleteManagedEndpoint(ctx context.Context,
	params *emrcontainers.DeleteManagedEndpointInput, _ ...func(*emrcontainers.Options),
) (*emrcontainers.DeleteManagedEndpointOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*emrcontainers.DeleteManagedEndpointOutput), args.Error(1)
}

func Test_EMRContainersManagedEndpoint_Properties(t *testing.T) {
	a := assert.New(t)
	now := time.Now().UTC().Truncate(time.Second)

	r := &EMRContainersManagedEndpoint{
		ID:               ptr.String("ecme-id"),
		ARN:              ptr.String("ecme-arn"),
		Name:             ptr.String("ecme-name"),
		VirtualClusterID: ptr.String("ecme-virtual-cluster-id"),
		Type:             ptr.String("ecme-type"),
		State:            "ecme-state",
		CreatedAt:        &now,
		Tags:             map[string]string{"ecme-tag": "ecme-tag-value"},
	}

	props := r.Properties()

	a.Equal("ecme-id", props.Get("ID"))
	a.Equal("ecme-arn", props.Get("ARN"))
	a.Equal("ecme-name", props.Get("Name"))
	a.Equal("ecme-virtual-cluster-id", props.Get("VirtualClusterID"))
	a.Equal("ecme-type", props.Get("Type"))
	a.Equal("ecme-state", props.Get("State"))
	a.Equal(now.Format(time.RFC3339), props.Get("CreatedAt"))
	a.Equal("ecme-tag-value", props.Get("tag:ecme-tag"))
}

func Test_EMRContainersManagedEndpoint_String(t *testing.T) {
	a := assert.New(t)

	r := &EMRContainersManagedEndpoint{
		Name: ptr.String("ecme-name-string"),
	}

	a.Equal("ecme-name-string", r.String())
}

func Test_EMRContainersManagedEndpoint_Filter_NotFiltered(t *testing.T) {
	a := assert.New(t)

	r := &EMRContainersManagedEndpoint{
		State: string(emrcontainerstypes.EndpointStateActive),
	}

	err := r.Filter()
	a.NoError(err)
}

func Test_EMRContainersManagedEndpoint_Filter_Filtered1(t *testing.T) {
	a := assert.New(t)

	r := &EMRContainersManagedEndpoint{
		State: string(emrcontainerstypes.EndpointStateTerminated),
	}

	err := r.Filter()
	a.Error(err)
	a.Contains(err.Error(), "already terminated")
}

func Test_Mock_EMRContainersManagedEndpoint_Remove(t *testing.T) {
	a := assert.New(t)

	mockSvc := new(mockEMRContainersManagedEndpointClient)

	r := &EMRContainersManagedEndpoint{
		svc:              mockSvc,
		ID:               ptr.String("ecme-id-remove"),
		VirtualClusterID: ptr.String("ecme-virtual-cluster-id-remove"),
	}

	mockSvc.On("DeleteManagedEndpoint", mock.Anything, &emrcontainers.DeleteManagedEndpointInput{
		Id:               ptr.String("ecme-id-remove"),
		VirtualClusterId: ptr.String("ecme-virtual-cluster-id-remove"),
	}).Return(&emrcontainers.DeleteManagedEndpointOutput{}, nil).Once()

	err := r.Remove(context.TODO())
	a.NoError(err)
	mockSvc.AssertExpectations(t)
}

func Test_Mock_EMRContainersManagedEndpoint_List(t *testing.T) {
	a := assert.New(t)
	parentID := "ecme-parent"
	tagKey := "ecme-tag"
	tagValue := "ecme-tag-value"
	now := time.Now().UTC().Truncate(time.Second)

	mockSvc := new(mockEMRContainersManagedEndpointClient)

	mockSvc.On("ListVirtualClusters", mock.Anything, mock.Anything).Return(&emrcontainers.ListVirtualClustersOutput{
		VirtualClusters: []emrcontainerstypes.VirtualCluster{
			{Id: ptr.String(parentID), State: emrcontainerstypes.VirtualClusterStateRunning},
			{Id: ptr.String("ecme-parent-terminated"), State: emrcontainerstypes.VirtualClusterStateTerminated},
		},
	}, nil).Once()

	firstPage := mock.MatchedBy(func(in *emrcontainers.ListManagedEndpointsInput) bool {
		return in.NextToken == nil && aws.ToString(in.VirtualClusterId) == parentID
	})
	secondPage := mock.MatchedBy(func(in *emrcontainers.ListManagedEndpointsInput) bool {
		return aws.ToString(in.NextToken) == "ecme-page-2" && aws.ToString(in.VirtualClusterId) == parentID
	})

	page1 := &emrcontainers.ListManagedEndpointsOutput{
		Endpoints: []emrcontainerstypes.Endpoint{
			{
				Id:               ptr.String("ecme-id-0"),
				Arn:              ptr.String("ecme-arn-0"),
				Name:             ptr.String("ecme-name-0"),
				VirtualClusterId: ptr.String("ecme-virtual-cluster-id-0"),
				Type:             ptr.String("ecme-type-0"),
				State:            "ecme-state-0",
				CreatedAt:        &now,
				Tags:             map[string]string{tagKey: tagValue},
			},
		},
		NextToken: ptr.String("ecme-page-2"),
	}
	mockSvc.On("ListManagedEndpoints", mock.Anything, firstPage).Return(page1, nil).Once()

	page2 := &emrcontainers.ListManagedEndpointsOutput{
		Endpoints: []emrcontainerstypes.Endpoint{
			{
				Id:               ptr.String("ecme-id-1"),
				Arn:              ptr.String("ecme-arn-1"),
				Name:             ptr.String("ecme-name-1"),
				VirtualClusterId: ptr.String("ecme-virtual-cluster-id-1"),
				Type:             ptr.String("ecme-type-1"),
				State:            "ecme-state-1",
				CreatedAt:        &now,
				Tags:             map[string]string{tagKey: tagValue},
			},
		},
	}
	mockSvc.On("ListManagedEndpoints", mock.Anything, secondPage).Return(page2, nil).Once()

	lister := EMRContainersManagedEndpointLister{mockSvc: mockSvc}

	resources, err := lister.List(context.TODO(), testListerOpts)
	a.NoError(err)
	a.Len(resources, 2)

	r := resources[0].(*EMRContainersManagedEndpoint)
	a.Equal("ecme-id-0", aws.ToString(r.ID))
	a.Equal("ecme-arn-0", aws.ToString(r.ARN))
	a.Equal("ecme-name-0", aws.ToString(r.Name))
	a.Equal("ecme-virtual-cluster-id-0", aws.ToString(r.VirtualClusterID))
	a.Equal("ecme-type-0", aws.ToString(r.Type))
	a.Equal("ecme-state-0", r.State)
	a.Equal(now, *r.CreatedAt)
	a.Equal(tagValue, r.Tags[tagKey])

	r = resources[1].(*EMRContainersManagedEndpoint)
	a.Equal("ecme-id-1", aws.ToString(r.ID))
	a.Equal("ecme-arn-1", aws.ToString(r.ARN))
	a.Equal("ecme-name-1", aws.ToString(r.Name))
	a.Equal("ecme-virtual-cluster-id-1", aws.ToString(r.VirtualClusterID))
	a.Equal("ecme-type-1", aws.ToString(r.Type))
	a.Equal("ecme-state-1", r.State)
	a.Equal(now, *r.CreatedAt)
	a.Equal(tagValue, r.Tags[tagKey])

	mockSvc.AssertExpectations(t)
}
