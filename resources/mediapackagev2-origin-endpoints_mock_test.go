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

type mockMediaPackageV2OriginEndpointClient struct {
	mock.Mock
}

func (m *mockMediaPackageV2OriginEndpointClient) ListChannelGroups(ctx context.Context,
	params *mediapackagev2.ListChannelGroupsInput, _ ...func(*mediapackagev2.Options)) (*mediapackagev2.ListChannelGroupsOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*mediapackagev2.ListChannelGroupsOutput), args.Error(1)
}

func (m *mockMediaPackageV2OriginEndpointClient) ListChannels(ctx context.Context,
	params *mediapackagev2.ListChannelsInput, _ ...func(*mediapackagev2.Options)) (*mediapackagev2.ListChannelsOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*mediapackagev2.ListChannelsOutput), args.Error(1)
}

func (m *mockMediaPackageV2OriginEndpointClient) ListOriginEndpoints(ctx context.Context,
	params *mediapackagev2.ListOriginEndpointsInput,
	_ ...func(*mediapackagev2.Options)) (*mediapackagev2.ListOriginEndpointsOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*mediapackagev2.ListOriginEndpointsOutput), args.Error(1)
}

func (m *mockMediaPackageV2OriginEndpointClient) ListTagsForResource(ctx context.Context,
	params *mediapackagev2.ListTagsForResourceInput,
	_ ...func(*mediapackagev2.Options)) (*mediapackagev2.ListTagsForResourceOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*mediapackagev2.ListTagsForResourceOutput), args.Error(1)
}

func (m *mockMediaPackageV2OriginEndpointClient) DeleteOriginEndpoint(ctx context.Context,
	params *mediapackagev2.DeleteOriginEndpointInput,
	_ ...func(*mediapackagev2.Options)) (*mediapackagev2.DeleteOriginEndpointOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*mediapackagev2.DeleteOriginEndpointOutput), args.Error(1)
}

func Test_Mock_MediaPackageV2OriginEndpoint_List(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockMediaPackageV2OriginEndpointClient)

	mockSvc.On("ListChannelGroups", mock.Anything, mock.Anything).Return(&mediapackagev2.ListChannelGroupsOutput{
		Items: []mediapackagev2types.ChannelGroupListConfiguration{
			{ChannelGroupName: ptr.String("group-1")},
		},
	}, nil)

	mockSvc.On("ListChannels", mock.Anything, mock.MatchedBy(func(in *mediapackagev2.ListChannelsInput) bool {
		return ptr.ToString(in.ChannelGroupName) == "group-1"
	})).Return(&mediapackagev2.ListChannelsOutput{
		Items: []mediapackagev2types.ChannelListConfiguration{
			{ChannelGroupName: ptr.String("group-1"), ChannelName: ptr.String("channel-1")},
		},
	}, nil)

	mockSvc.On("ListOriginEndpoints", mock.Anything, mock.MatchedBy(func(in *mediapackagev2.ListOriginEndpointsInput) bool {
		return ptr.ToString(in.ChannelGroupName) == "group-1" && ptr.ToString(in.ChannelName) == "channel-1" &&
			in.NextToken == nil
	})).Return(&mediapackagev2.ListOriginEndpointsOutput{
		Items: []mediapackagev2types.OriginEndpointListConfiguration{
			{
				OriginEndpointName: ptr.String("endpoint-1"),
				Arn:                ptr.String("arn-1"),
				ContainerType:      mediapackagev2types.ContainerTypeTs,
			},
		},
		NextToken: ptr.String(mockNextPageToken),
	}, nil).Once()

	mockSvc.On("ListOriginEndpoints", mock.Anything, mock.MatchedBy(func(in *mediapackagev2.ListOriginEndpointsInput) bool {
		return ptr.ToString(in.NextToken) == mockNextPageToken
	})).Return(&mediapackagev2.ListOriginEndpointsOutput{
		Items: []mediapackagev2types.OriginEndpointListConfiguration{
			{
				OriginEndpointName: ptr.String("endpoint-2"),
				Arn:                ptr.String("arn-2"),
				ContainerType:      mediapackagev2types.ContainerTypeCmaf,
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
	}).Return(&mediapackagev2.ListTagsForResourceOutput{}, nil)

	lister := MediaPackageV2OriginEndpointLister{mockSvc: mockSvc}

	resources, err := lister.List(context.TODO(), testListerOpts)
	a.Nil(err)
	a.Len(resources, 2)

	first := resources[0].(*MediaPackageV2OriginEndpoint)
	a.Equal("endpoint-1", ptr.ToString(first.Name))
	a.Equal("group-1", ptr.ToString(first.ChannelGroupName))
	a.Equal("channel-1", ptr.ToString(first.ChannelName))
	a.Equal("TS", first.ContainerType)
	a.Equal("test", first.Tags["Environment"])

	second := resources[1].(*MediaPackageV2OriginEndpoint)
	a.Equal("endpoint-2", second.String())
	a.Equal("CMAF", second.ContainerType)

	mockSvc.AssertExpectations(t)
}

func Test_Mock_MediaPackageV2OriginEndpoint_Remove(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockMediaPackageV2OriginEndpointClient)

	resource := MediaPackageV2OriginEndpoint{
		svc:              mockSvc,
		Name:             ptr.String("endpoint-1"),
		ChannelGroupName: ptr.String("group-1"),
		ChannelName:      ptr.String("channel-1"),
	}

	mockSvc.On("DeleteOriginEndpoint", mock.Anything, &mediapackagev2.DeleteOriginEndpointInput{
		ChannelGroupName:   ptr.String("group-1"),
		ChannelName:        ptr.String("channel-1"),
		OriginEndpointName: ptr.String("endpoint-1"),
	}).Return(&mediapackagev2.DeleteOriginEndpointOutput{}, nil)

	err := resource.Remove(context.TODO())
	a.Nil(err)
	mockSvc.AssertExpectations(t)
}

func Test_MediaPackageV2OriginEndpoint_Properties(t *testing.T) {
	a := assert.New(t)
	testTime := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)

	resource := MediaPackageV2OriginEndpoint{
		Name:             ptr.String("endpoint-1"),
		ChannelGroupName: ptr.String("group-1"),
		ChannelName:      ptr.String("channel-1"),
		ARN:              ptr.String("arn-1"),
		ContainerType:    "TS",
		Description:      ptr.String("description-1"),
		CreatedAt:        &testTime,
		ModifiedAt:       &testTime,
		Tags:             map[string]string{"Environment": "test"},
	}

	props := resource.Properties()
	a.Equal("endpoint-1", props.Get("Name"))
	a.Equal("group-1", props.Get("ChannelGroupName"))
	a.Equal("channel-1", props.Get("ChannelName"))
	a.Equal("arn-1", props.Get("ARN"))
	a.Equal("TS", props.Get("ContainerType"))
	a.Equal("description-1", props.Get("Description"))
	a.Equal(testTime.Format(time.RFC3339), props.Get("CreatedAt"))
	a.Equal(testTime.Format(time.RFC3339), props.Get("ModifiedAt"))
	a.Equal("test", props.Get("tag:Environment"))
}

func Test_MediaPackageV2OriginEndpoint_String(t *testing.T) {
	a := assert.New(t)

	resource := MediaPackageV2OriginEndpoint{
		Name: ptr.String("endpoint-1"),
	}

	a.Equal("endpoint-1", resource.String())
}
