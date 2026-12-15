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

type mockMediaPackageV2ChannelGroupClient struct {
	mock.Mock
}

func (m *mockMediaPackageV2ChannelGroupClient) ListChannelGroups(ctx context.Context,
	params *mediapackagev2.ListChannelGroupsInput, _ ...func(*mediapackagev2.Options),
) (*mediapackagev2.ListChannelGroupsOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*mediapackagev2.ListChannelGroupsOutput), args.Error(1)
}

func (m *mockMediaPackageV2ChannelGroupClient) ListTagsForResource(ctx context.Context,
	params *mediapackagev2.ListTagsForResourceInput, _ ...func(*mediapackagev2.Options),
) (*mediapackagev2.ListTagsForResourceOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*mediapackagev2.ListTagsForResourceOutput), args.Error(1)
}

func (m *mockMediaPackageV2ChannelGroupClient) DeleteChannelGroup(ctx context.Context,
	params *mediapackagev2.DeleteChannelGroupInput, _ ...func(*mediapackagev2.Options),
) (*mediapackagev2.DeleteChannelGroupOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*mediapackagev2.DeleteChannelGroupOutput), args.Error(1)
}

func Test_Mock_MediaPackageV2ChannelGroup_List(t *testing.T) {
	a := assert.New(t)
	testTime := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	mockSvc := new(mockMediaPackageV2ChannelGroupClient)

	mockSvc.On("ListChannelGroups", mock.Anything, mock.MatchedBy(func(in *mediapackagev2.ListChannelGroupsInput) bool {
		return in.NextToken == nil
	})).Return(&mediapackagev2.ListChannelGroupsOutput{
		Items: []mediapackagev2types.ChannelGroupListConfiguration{
			{
				ChannelGroupName: ptr.String("name-1"),
				Arn:              ptr.String("arn-1"),
				Description:      ptr.String("description-1"),
				CreatedAt:        &testTime,
				ModifiedAt:       &testTime,
			},
		},
		NextToken: ptr.String(mockNextPageToken),
	}, nil).Once()

	mockSvc.On("ListChannelGroups", mock.Anything, mock.MatchedBy(func(in *mediapackagev2.ListChannelGroupsInput) bool {
		return ptr.ToString(in.NextToken) == mockNextPageToken
	})).Return(&mediapackagev2.ListChannelGroupsOutput{
		Items: []mediapackagev2types.ChannelGroupListConfiguration{
			{
				ChannelGroupName: ptr.String("name-2"),
				Arn:              ptr.String("arn-2"),
				Description:      ptr.String("description-2"),
				CreatedAt:        &testTime,
				ModifiedAt:       &testTime,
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

	lister := MediaPackageV2ChannelGroupLister{mockSvc: mockSvc}

	resources, err := lister.List(context.TODO(), testListerOpts)
	a.Nil(err)
	a.Len(resources, 2)

	first := resources[0].(*MediaPackageV2ChannelGroup)
	a.Equal("name-1", ptr.ToString(first.Name))
	a.Equal("arn-1", ptr.ToString(first.ARN))
	a.Equal("description-1", ptr.ToString(first.Description))
	a.Equal("test", first.Tags["Environment"])

	second := resources[1].(*MediaPackageV2ChannelGroup)
	a.Equal("name-2", second.String())

	mockSvc.AssertExpectations(t)
}

func Test_Mock_MediaPackageV2ChannelGroup_Remove(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockMediaPackageV2ChannelGroupClient)

	resource := MediaPackageV2ChannelGroup{
		svc:  mockSvc,
		Name: ptr.String("name-1"),
	}

	mockSvc.On("DeleteChannelGroup", mock.Anything, &mediapackagev2.DeleteChannelGroupInput{
		ChannelGroupName: resource.Name,
	}).Return(&mediapackagev2.DeleteChannelGroupOutput{}, nil)

	err := resource.Remove(context.TODO())
	a.Nil(err)
	mockSvc.AssertExpectations(t)
}

func Test_MediaPackageV2ChannelGroup_Properties(t *testing.T) {
	a := assert.New(t)
	testTime := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)

	resource := MediaPackageV2ChannelGroup{
		Name:        ptr.String("name-1"),
		ARN:         ptr.String("arn-1"),
		Description: ptr.String("description-1"),
		CreatedAt:   &testTime,
		ModifiedAt:  &testTime,
		Tags:        map[string]string{"Environment": "test"},
	}

	props := resource.Properties()
	a.Equal("name-1", props.Get("Name"))
	a.Equal("arn-1", props.Get("ARN"))
	a.Equal("description-1", props.Get("Description"))
	a.Equal(testTime.Format(time.RFC3339), props.Get("CreatedAt"))
	a.Equal(testTime.Format(time.RFC3339), props.Get("ModifiedAt"))
	a.Equal("test", props.Get("tag:Environment"))
}

func Test_MediaPackageV2ChannelGroup_String(t *testing.T) {
	a := assert.New(t)

	resource := MediaPackageV2ChannelGroup{
		Name: ptr.String("name-1"),
	}

	a.Equal("name-1", resource.String())
}

func Test_MediaPackageV2ChannelGroup_DependsOn(t *testing.T) {
	a := assert.New(t)

	resource := MediaPackageV2ChannelGroup{}
	a.Equal([]string{
		MediaPackageV2ChannelResource,
	}, resource.DependsOn())
}
