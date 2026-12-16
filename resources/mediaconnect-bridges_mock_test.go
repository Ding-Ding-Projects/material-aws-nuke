package resources

import (
	"context"
	"testing"

	"github.com/gotidy/ptr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"github.com/aws/aws-sdk-go-v2/service/mediaconnect"
	mediaconnecttypes "github.com/aws/aws-sdk-go-v2/service/mediaconnect/types"
)

type mockMediaConnectBridgeClient struct {
	mock.Mock
}

func (m *mockMediaConnectBridgeClient) ListBridges(ctx context.Context,
	params *mediaconnect.ListBridgesInput, _ ...func(*mediaconnect.Options),
) (*mediaconnect.ListBridgesOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*mediaconnect.ListBridgesOutput), args.Error(1)
}

func (m *mockMediaConnectBridgeClient) ListTagsForResource(ctx context.Context,
	params *mediaconnect.ListTagsForResourceInput, _ ...func(*mediaconnect.Options),
) (*mediaconnect.ListTagsForResourceOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*mediaconnect.ListTagsForResourceOutput), args.Error(1)
}

func (m *mockMediaConnectBridgeClient) DeleteBridge(ctx context.Context,
	params *mediaconnect.DeleteBridgeInput, _ ...func(*mediaconnect.Options),
) (*mediaconnect.DeleteBridgeOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*mediaconnect.DeleteBridgeOutput), args.Error(1)
}

func (m *mockMediaConnectBridgeClient) UpdateBridgeState(ctx context.Context,
	params *mediaconnect.UpdateBridgeStateInput, _ ...func(*mediaconnect.Options),
) (*mediaconnect.UpdateBridgeStateOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*mediaconnect.UpdateBridgeStateOutput), args.Error(1)
}

func Test_Mock_MediaConnectBridge_List(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockMediaConnectBridgeClient)

	mockSvc.On("ListBridges", mock.Anything, mock.MatchedBy(func(in *mediaconnect.ListBridgesInput) bool {
		return in.NextToken == nil
	})).Return(&mediaconnect.ListBridgesOutput{
		Bridges: []mediaconnecttypes.ListedBridge{
			{
				BridgeArn:    ptr.String("arn-1"),
				Name:         ptr.String("name-1"),
				BridgeState:  mediaconnecttypes.BridgeStateStandby,
				BridgeType:   ptr.String("ingress"),
				PlacementArn: ptr.String("placementarn-1"),
			},
		},
		NextToken: ptr.String(mockNextPageToken),
	}, nil).Once()

	mockSvc.On("ListBridges", mock.Anything, mock.MatchedBy(func(in *mediaconnect.ListBridgesInput) bool {
		return ptr.ToString(in.NextToken) == mockNextPageToken
	})).Return(&mediaconnect.ListBridgesOutput{
		Bridges: []mediaconnecttypes.ListedBridge{
			{
				BridgeArn:    ptr.String("arn-2"),
				Name:         ptr.String("name-2"),
				BridgeState:  mediaconnecttypes.BridgeStateStandby,
				BridgeType:   ptr.String("ingress"),
				PlacementArn: ptr.String("placementarn-2"),
			},
		},
	}, nil).Once()

	mockSvc.On("ListTagsForResource", mock.Anything, &mediaconnect.ListTagsForResourceInput{
		ResourceArn: ptr.String("arn-1"),
	}).Return(&mediaconnect.ListTagsForResourceOutput{
		Tags: map[string]string{"Environment": "test"},
	}, nil)

	mockSvc.On("ListTagsForResource", mock.Anything, &mediaconnect.ListTagsForResourceInput{
		ResourceArn: ptr.String("arn-2"),
	}).Return(&mediaconnect.ListTagsForResourceOutput{
		Tags: map[string]string{"Environment": "test"},
	}, nil)

	lister := MediaConnectBridgeLister{mockSvc: mockSvc}

	resources, err := lister.List(context.TODO(), testListerOpts)
	a.Nil(err)
	a.Len(resources, 2)

	first := resources[0].(*MediaConnectBridge)
	a.Equal("arn-1", ptr.ToString(first.ARN))
	a.Equal("name-1", ptr.ToString(first.Name))
	a.Equal(string(mediaconnecttypes.BridgeStateStandby), first.State)
	a.Equal("ingress", ptr.ToString(first.BridgeType))
	a.Equal("placementarn-1", ptr.ToString(first.PlacementARN))
	a.Equal("test", first.Tags["Environment"])

	second := resources[1].(*MediaConnectBridge)
	a.Equal("name-2", second.String())

	mockSvc.AssertExpectations(t)
}

func Test_Mock_MediaConnectBridge_Remove(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockMediaConnectBridgeClient)

	resource := MediaConnectBridge{
		svc:   mockSvc,
		ARN:   ptr.String("arn-1"),
		State: string(mediaconnecttypes.BridgeStateStandby),
	}

	mockSvc.On("DeleteBridge", mock.Anything, &mediaconnect.DeleteBridgeInput{
		BridgeArn: resource.ARN,
	}).Return(&mediaconnect.DeleteBridgeOutput{}, nil)

	err := resource.Remove(context.TODO())
	a.Nil(err)
	mockSvc.AssertExpectations(t)
}

func Test_MediaConnectBridge_Properties(t *testing.T) {
	a := assert.New(t)

	resource := MediaConnectBridge{
		ARN:          ptr.String("arn-1"),
		Name:         ptr.String("name-1"),
		State:        string(mediaconnecttypes.BridgeStateStandby),
		BridgeType:   ptr.String("ingress"),
		PlacementARN: ptr.String("placementarn-1"),
		Tags:         map[string]string{"Environment": "test"},
	}

	props := resource.Properties()
	a.Equal("arn-1", props.Get("ARN"))
	a.Equal("name-1", props.Get("Name"))
	a.Equal(string(mediaconnecttypes.BridgeStateStandby), props.Get("State"))
	a.Equal("ingress", props.Get("BridgeType"))
	a.Equal("placementarn-1", props.Get("PlacementARN"))
	a.Equal("test", props.Get("tag:Environment"))
}

func Test_MediaConnectBridge_String(t *testing.T) {
	a := assert.New(t)

	resource := MediaConnectBridge{
		Name: ptr.String("name-1"),
	}

	a.Equal("name-1", resource.String())
}

func Test_MediaConnectBridge_Filter(t *testing.T) {
	cases := []struct {
		name      string
		resource  MediaConnectBridge
		expectErr bool
	}{
		{
			name:      "MediaConnectBridge standby",
			resource:  MediaConnectBridge{State: string(mediaconnecttypes.BridgeStateStandby)},
			expectErr: false,
		},
		{
			name:      "MediaConnectBridge deleting",
			resource:  MediaConnectBridge{State: string(mediaconnecttypes.BridgeStateDeleting)},
			expectErr: true,
		},
		{
			name:      "MediaConnectBridge deleted",
			resource:  MediaConnectBridge{State: string(mediaconnecttypes.BridgeStateDeleted)},
			expectErr: true,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.resource.Filter()
			if tc.expectErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func Test_Mock_MediaConnectBridge_Remove_Active(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockMediaConnectBridgeClient)

	resource := MediaConnectBridge{
		svc:   mockSvc,
		ARN:   ptr.String("arn:aws:mediaconnect:us-east-2:012345678901:bridge:1:bridge-1"),
		State: "ACTIVE",
	}

	mockSvc.On("UpdateBridgeState", mock.Anything, &mediaconnect.UpdateBridgeStateInput{
		BridgeArn:    resource.ARN,
		DesiredState: mediaconnecttypes.DesiredStateStandby,
	}).Return(&mediaconnect.UpdateBridgeStateOutput{}, nil).Once()

	mockSvc.On("DeleteBridge", mock.Anything, &mediaconnect.DeleteBridgeInput{
		BridgeArn: resource.ARN,
	}).Return(&mediaconnect.DeleteBridgeOutput{}, nil).Twice()

	a.Nil(resource.Remove(context.TODO()))
	a.True(resource.stopRequested)

	a.Nil(resource.Remove(context.TODO()))
	mockSvc.AssertExpectations(t)
}
