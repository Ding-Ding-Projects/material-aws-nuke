package resources

import (
	"context"
	"testing"

	"github.com/gotidy/ptr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"github.com/aws/aws-sdk-go-v2/service/groundstation"
	groundstationtypes "github.com/aws/aws-sdk-go-v2/service/groundstation/types"
)

type mockGroundStationDataflowEndpointGroupClient struct {
	mock.Mock
}

func (m *mockGroundStationDataflowEndpointGroupClient) ListDataflowEndpointGroups(
	ctx context.Context, params *groundstation.ListDataflowEndpointGroupsInput, _ ...func(*groundstation.Options),
) (*groundstation.ListDataflowEndpointGroupsOutput, error) {
	args := m.Called(ctx, params)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*groundstation.ListDataflowEndpointGroupsOutput), args.Error(1)
}

func (m *mockGroundStationDataflowEndpointGroupClient) DeleteDataflowEndpointGroup(
	ctx context.Context, params *groundstation.DeleteDataflowEndpointGroupInput, _ ...func(*groundstation.Options),
) (*groundstation.DeleteDataflowEndpointGroupOutput, error) {
	args := m.Called(ctx, params)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*groundstation.DeleteDataflowEndpointGroupOutput), args.Error(1)
}

func Test_Mock_GroundStationDataflowEndpointGroup_List(t *testing.T) {
	a := assert.New(t)

	mockSvc := new(mockGroundStationDataflowEndpointGroupClient)
	firstPage := mock.MatchedBy(func(in *groundstation.ListDataflowEndpointGroupsInput) bool {
		return in.NextToken == nil
	})
	secondPage := mock.MatchedBy(func(in *groundstation.ListDataflowEndpointGroupsInput) bool {
		return ptr.ToString(in.NextToken) == "GroundStationDataflowEndpointGroup-page-2"
	})

	page1 := &groundstation.ListDataflowEndpointGroupsOutput{
		DataflowEndpointGroupList: []groundstationtypes.DataflowEndpointListItem{{
			DataflowEndpointGroupId:  ptr.String("test-id"),
			DataflowEndpointGroupArn: ptr.String("test-arn"),
		}},
		NextToken: ptr.String("GroundStationDataflowEndpointGroup-page-2"),
	}
	page2 := &groundstation.ListDataflowEndpointGroupsOutput{
		DataflowEndpointGroupList: []groundstationtypes.DataflowEndpointListItem{{
			DataflowEndpointGroupId: ptr.String("test-id-2"),
		}},
	}

	mockSvc.On("ListDataflowEndpointGroups", mock.Anything, firstPage).Return(page1, nil).Once()
	mockSvc.On("ListDataflowEndpointGroups", mock.Anything, secondPage).Return(page2, nil).Once()

	lister := GroundStationDataflowEndpointGroupLister{mockSvc: mockSvc}

	resources, err := lister.List(context.TODO(), testListerOpts)
	a.Nil(err)
	a.Len(resources, 2)

	first := resources[0].(*GroundStationDataflowEndpointGroup)
	a.Equal("test-id", *first.ID)
	a.Equal("test-arn", *first.ARN)

	second := resources[1].(*GroundStationDataflowEndpointGroup)
	a.Equal("test-id-2", *second.ID)
	mockSvc.AssertExpectations(t)
}

func Test_Mock_GroundStationDataflowEndpointGroup_Remove(t *testing.T) {
	a := assert.New(t)

	mockSvc := new(mockGroundStationDataflowEndpointGroupClient)
	resource := GroundStationDataflowEndpointGroup{
		svc: mockSvc,
		ID:  ptr.String("test-id"),
		ARN: ptr.String("test-arn"),
	}

	mockSvc.On("DeleteDataflowEndpointGroup", mock.Anything, &groundstation.DeleteDataflowEndpointGroupInput{
		DataflowEndpointGroupId: resource.ID,
	}).Return(&groundstation.DeleteDataflowEndpointGroupOutput{}, nil)

	err := resource.Remove(context.TODO())
	a.Nil(err)
	mockSvc.AssertExpectations(t)
}

func Test_GroundStationDataflowEndpointGroup_Properties(t *testing.T) {
	a := assert.New(t)
	resource := GroundStationDataflowEndpointGroup{
		ID:  ptr.String("test-id"),
		ARN: ptr.String("test-arn"),
	}

	props := resource.Properties()
	a.Equal("test-id", props.Get("ID"))
	a.Equal("test-arn", props.Get("ARN"))

	a.Equal("test-id", resource.String())
}
