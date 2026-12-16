package resources

import (
	"context"
	"testing"
	"time"

	"github.com/gotidy/ptr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"github.com/aws/aws-sdk-go-v2/service/mediapackagev2"
	mediapackagev2types "github.com/aws/aws-sdk-go-v2/service/mediapackagev2/types"
)

const (
	testParentID = "parent-1"
)

type mockMediaPackageV2ChannelClient struct {
	mock.Mock
}

func (m *mockMediaPackageV2ChannelClient) ListChannelGroups(ctx context.Context,
	params *mediapackagev2.ListChannelGroupsInput, _ ...func(*mediapackagev2.Options),
) (*mediapackagev2.ListChannelGroupsOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*mediapackagev2.ListChannelGroupsOutput), args.Error(1)
}

func (m *mockMediaPackageV2ChannelClient) ListChannels(ctx context.Context,
	params *mediapackagev2.ListChannelsInput, _ ...func(*mediapackagev2.Options),
) (*mediapackagev2.ListChannelsOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*mediapackagev2.ListChannelsOutput), args.Error(1)
}

func (m *mockMediaPackageV2ChannelClient) ListTagsForResource(ctx context.Context,
	params *mediapackagev2.ListTagsForResourceInput, _ ...func(*mediapackagev2.Options),
) (*mediapackagev2.ListTagsForResourceOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*mediapackagev2.ListTagsForResourceOutput), args.Error(1)
}

func (m *mockMediaPackageV2ChannelClient) DeleteChannel(ctx context.Context,
	params *mediapackagev2.DeleteChannelInput, _ ...func(*mediapackagev2.Options),
) (*mediapackagev2.DeleteChannelOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*mediapackagev2.DeleteChannelOutput), args.Error(1)
}

func Test_Mock_MediaPackageV2Channel_List(t *testing.T) {
	a := assert.New(t)
	testTime := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	mockSvc := new(mockMediaPackageV2ChannelClient)

	mockSvc.On("ListChannelGroups", mock.Anything, mock.Anything).Return(&mediapackagev2.ListChannelGroupsOutput{
		Items: []mediapackagev2types.ChannelGroupListConfiguration{
			{ChannelGroupName: ptr.String(testParentID)},
		},
	}, nil)

	mockSvc.On("ListChannels", mock.Anything, mock.MatchedBy(func(in *mediapackagev2.ListChannelsInput) bool {
		return in.NextToken == nil && ptr.ToString(in.ChannelGroupName) == testParentID
	})).Return(&mediapackagev2.ListChannelsOutput{
		Items: []mediapackagev2types.ChannelListConfiguration{
			{
				ChannelName: ptr.String("name-1"),
				Arn:         ptr.String("arn-1"),
				Description: ptr.String("description-1"),
				InputType:   mediapackagev2types.InputTypeHls,
				CreatedAt:   &testTime,
				ModifiedAt:  &testTime,
			},
		},
		NextToken: ptr.String(mockNextPageToken),
	}, nil).Once()

	mockSvc.On("ListChannels", mock.Anything, mock.MatchedBy(func(in *mediapackagev2.ListChannelsInput) bool {
		return ptr.ToString(in.NextToken) == mockNextPageToken
	})).Return(&mediapackagev2.ListChannelsOutput{
		Items: []mediapackagev2types.ChannelListConfiguration{
			{
				ChannelName: ptr.String("name-2"),
				Arn:         ptr.String("arn-2"),
				Description: ptr.String("description-2"),
				InputType:   mediapackagev2types.InputTypeHls,
				CreatedAt:   &testTime,
				ModifiedAt:  &testTime,
			},
		},
	}, nil).Once()

	mockSvc.On("ListTagsForResource", mock.Anything, &mediapackagev2.ListTagsForResourceInput{
		ResourceArn: ptr.String("arn-1"),
	}).Return(&mediapackagev2.ListTagsForResourceOutput{
		Tags: map[string]string{"Environment": "test"},
	}, nil)

	mockSvc.On("ListTagsForResource", mock.Anything, &mediapackagev2.ListTagsForResourceInput{
		ResourceArn: ptr.String("arn-2"),
	}).Return(&mediapackagev2.ListTagsForResourceOutput{
		Tags: map[string]string{"Environment": "test"},
	}, nil)

	lister := MediaPackageV2ChannelLister{mockSvc: mockSvc}

	resources, err := lister.List(context.TODO(), testListerOpts)
	a.Nil(err)
	a.Len(resources, 2)

	first := resources[0].(*MediaPackageV2Channel)
	a.Equal("name-1", ptr.ToString(first.Name))
	a.Equal(testParentID, ptr.ToString(first.ChannelGroupName))
	a.Equal("arn-1", ptr.ToString(first.ARN))
	a.Equal("description-1", ptr.ToString(first.Description))
	a.Equal(string(mediapackagev2types.InputTypeHls), first.InputType)
	a.Equal("test", first.Tags["Environment"])

	second := resources[1].(*MediaPackageV2Channel)
	a.Equal("name-2", second.String())

	mockSvc.AssertExpectations(t)
}

func Test_Mock_MediaPackageV2Channel_Remove(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockMediaPackageV2ChannelClient)

	resource := MediaPackageV2Channel{
		svc:              mockSvc,
		Name:             ptr.String("name-1"),
		ChannelGroupName: ptr.String(testParentID),
	}

	mockSvc.On("DeleteChannel", mock.Anything, &mediapackagev2.DeleteChannelInput{
		ChannelGroupName: resource.ChannelGroupName,
		ChannelName:      resource.Name,
	}).Return(&mediapackagev2.DeleteChannelOutput{}, nil)

	err := resource.Remove(context.TODO())
	a.Nil(err)
	mockSvc.AssertExpectations(t)
}

func Test_MediaPackageV2Channel_Properties(t *testing.T) {
	a := assert.New(t)
	testTime := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)

	resource := MediaPackageV2Channel{
		Name:             ptr.String("name-1"),
		ChannelGroupName: ptr.String(testParentID),
		ARN:              ptr.String("arn-1"),
		Description:      ptr.String("description-1"),
		InputType:        string(mediapackagev2types.InputTypeHls),
		CreatedAt:        &testTime,
		ModifiedAt:       &testTime,
		Tags:             map[string]string{"Environment": "test"},
	}

	props := resource.Properties()
	a.Equal("name-1", props.Get("Name"))
	a.Equal(testParentID, props.Get("ChannelGroupName"))
	a.Equal("arn-1", props.Get("ARN"))
	a.Equal("description-1", props.Get("Description"))
	a.Equal(string(mediapackagev2types.InputTypeHls), props.Get("InputType"))
	a.Equal(testTime.Format(time.RFC3339), props.Get("CreatedAt"))
	a.Equal(testTime.Format(time.RFC3339), props.Get("ModifiedAt"))
	a.Equal("test", props.Get("tag:Environment"))
}

func Test_MediaPackageV2Channel_String(t *testing.T) {
	a := assert.New(t)

	resource := MediaPackageV2Channel{
		Name: ptr.String("name-1"),
	}

	a.Equal("name-1", resource.String())
}

func Test_MediaPackageV2Channel_DependsOn(t *testing.T) {
	a := assert.New(t)

	resource := MediaPackageV2Channel{}
	a.Equal([]string{
		MediaPackageV2OriginEndpointResource,
	}, resource.DependsOn())
}
