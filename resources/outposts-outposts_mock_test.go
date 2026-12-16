package resources

import (
	"context"
	"testing"

	"github.com/gotidy/ptr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"github.com/aws/aws-sdk-go-v2/service/outposts"
	outpoststypes "github.com/aws/aws-sdk-go-v2/service/outposts/types"
)

type mockOutpostsOutpostClient struct {
	mock.Mock
}

func (m *mockOutpostsOutpostClient) ListOutposts(ctx context.Context,
	params *outposts.ListOutpostsInput, _ ...func(*outposts.Options),
) (*outposts.ListOutpostsOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*outposts.ListOutpostsOutput), args.Error(1)
}

func (m *mockOutpostsOutpostClient) DeleteOutpost(ctx context.Context,
	params *outposts.DeleteOutpostInput, _ ...func(*outposts.Options),
) (*outposts.DeleteOutpostOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*outposts.DeleteOutpostOutput), args.Error(1)
}

func Test_Mock_OutpostsOutpost_List(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockOutpostsOutpostClient)

	mockSvc.On("ListOutposts", mock.Anything, mock.MatchedBy(func(in *outposts.ListOutpostsInput) bool {
		return in.NextToken == nil
	})).Return(&outposts.ListOutpostsOutput{
		Outposts: []outpoststypes.Outpost{
			{
				OutpostId:        ptr.String("id-1"),
				Name:             ptr.String("name-1"),
				OutpostArn:       ptr.String("arn-1"),
				OwnerId:          ptr.String("012345678901"),
				SiteId:           ptr.String("siteid-1"),
				AvailabilityZone: ptr.String("us-east-2a"),
				LifeCycleStatus:  ptr.String("ACTIVE"),
				Description:      ptr.String("description-1"),
				Tags:             map[string]string{"Environment": "test"},
			},
		},
		NextToken: ptr.String(mockNextPageToken),
	}, nil).Once()

	mockSvc.On("ListOutposts", mock.Anything, mock.MatchedBy(func(in *outposts.ListOutpostsInput) bool {
		return ptr.ToString(in.NextToken) == mockNextPageToken
	})).Return(&outposts.ListOutpostsOutput{
		Outposts: []outpoststypes.Outpost{
			{
				OutpostId:        ptr.String("id-2"),
				Name:             ptr.String("name-2"),
				OutpostArn:       ptr.String("arn-2"),
				OwnerId:          ptr.String("012345678901"),
				SiteId:           ptr.String("siteid-2"),
				AvailabilityZone: ptr.String("us-east-2a"),
				LifeCycleStatus:  ptr.String("ACTIVE"),
				Description:      ptr.String("description-2"),
				Tags:             map[string]string{"Environment": "test"},
			},
		},
	}, nil).Once()

	lister := OutpostsOutpostLister{mockSvc: mockSvc}

	resources, err := lister.List(context.TODO(), testListerOpts)
	a.Nil(err)
	a.Len(resources, 2)

	first := resources[0].(*OutpostsOutpost)
	a.Equal("id-1", ptr.ToString(first.ID))
	a.Equal("name-1", ptr.ToString(first.Name))
	a.Equal("arn-1", ptr.ToString(first.ARN))
	a.Equal("012345678901", ptr.ToString(first.OwnerID))
	a.Equal("siteid-1", ptr.ToString(first.SiteID))
	a.Equal("us-east-2a", ptr.ToString(first.AvailabilityZone))
	a.Equal("ACTIVE", ptr.ToString(first.LifeCycleStatus))
	a.Equal("description-1", ptr.ToString(first.Description))
	a.Equal("test", first.Tags["Environment"])

	second := resources[1].(*OutpostsOutpost)
	a.Equal("name-2", second.String())

	mockSvc.AssertExpectations(t)
}

func Test_Mock_OutpostsOutpost_Remove(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockOutpostsOutpostClient)

	resource := OutpostsOutpost{
		svc: mockSvc,
		ID:  ptr.String("id-1"),
	}

	mockSvc.On("DeleteOutpost", mock.Anything, &outposts.DeleteOutpostInput{
		OutpostId: resource.ID,
	}).Return(&outposts.DeleteOutpostOutput{}, nil)

	err := resource.Remove(context.TODO())
	a.Nil(err)
	mockSvc.AssertExpectations(t)
}

func Test_OutpostsOutpost_Properties(t *testing.T) {
	a := assert.New(t)

	resource := OutpostsOutpost{
		ID:               ptr.String("id-1"),
		Name:             ptr.String("name-1"),
		ARN:              ptr.String("arn-1"),
		OwnerID:          ptr.String("012345678901"),
		SiteID:           ptr.String("siteid-1"),
		AvailabilityZone: ptr.String("us-east-2a"),
		LifeCycleStatus:  ptr.String("ACTIVE"),
		Description:      ptr.String("description-1"),
		Tags:             map[string]string{"Environment": "test"},
	}

	props := resource.Properties()
	a.Equal("id-1", props.Get("ID"))
	a.Equal("name-1", props.Get("Name"))
	a.Equal("arn-1", props.Get("ARN"))
	a.Equal("012345678901", props.Get("OwnerID"))
	a.Equal("siteid-1", props.Get("SiteID"))
	a.Equal("us-east-2a", props.Get("AvailabilityZone"))
	a.Equal("ACTIVE", props.Get("LifeCycleStatus"))
	a.Equal("description-1", props.Get("Description"))
	a.Equal("test", props.Get("tag:Environment"))
}

func Test_OutpostsOutpost_String(t *testing.T) {
	a := assert.New(t)

	resource := OutpostsOutpost{
		Name: ptr.String("name-1"),
	}

	a.Equal("name-1", resource.String())
}
