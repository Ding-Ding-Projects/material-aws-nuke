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

type mockMediaConnectGatewayClient struct {
	mock.Mock
}

func (m *mockMediaConnectGatewayClient) ListGateways(ctx context.Context,
	params *mediaconnect.ListGatewaysInput, _ ...func(*mediaconnect.Options),
) (*mediaconnect.ListGatewaysOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*mediaconnect.ListGatewaysOutput), args.Error(1)
}

func (m *mockMediaConnectGatewayClient) ListTagsForResource(ctx context.Context,
	params *mediaconnect.ListTagsForResourceInput, _ ...func(*mediaconnect.Options),
) (*mediaconnect.ListTagsForResourceOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*mediaconnect.ListTagsForResourceOutput), args.Error(1)
}

func (m *mockMediaConnectGatewayClient) DeleteGateway(ctx context.Context,
	params *mediaconnect.DeleteGatewayInput, _ ...func(*mediaconnect.Options),
) (*mediaconnect.DeleteGatewayOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*mediaconnect.DeleteGatewayOutput), args.Error(1)
}

func Test_Mock_MediaConnectGateway_List(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockMediaConnectGatewayClient)

	mockSvc.On("ListGateways", mock.Anything, mock.MatchedBy(func(in *mediaconnect.ListGatewaysInput) bool {
		return in.NextToken == nil
	})).Return(&mediaconnect.ListGatewaysOutput{
		Gateways: []mediaconnecttypes.ListedGateway{
			{
				GatewayArn:   ptr.String("arn-1"),
				Name:         ptr.String("name-1"),
				GatewayState: mediaconnecttypes.GatewayStateActive,
			},
		},
		NextToken: ptr.String(mockNextPageToken),
	}, nil).Once()

	mockSvc.On("ListGateways", mock.Anything, mock.MatchedBy(func(in *mediaconnect.ListGatewaysInput) bool {
		return ptr.ToString(in.NextToken) == mockNextPageToken
	})).Return(&mediaconnect.ListGatewaysOutput{
		Gateways: []mediaconnecttypes.ListedGateway{
			{
				GatewayArn:   ptr.String("arn-2"),
				Name:         ptr.String("name-2"),
				GatewayState: mediaconnecttypes.GatewayStateActive,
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

	lister := MediaConnectGatewayLister{mockSvc: mockSvc}

	resources, err := lister.List(context.TODO(), testListerOpts)
	a.Nil(err)
	a.Len(resources, 2)

	first := resources[0].(*MediaConnectGateway)
	a.Equal("arn-1", ptr.ToString(first.ARN))
	a.Equal("name-1", ptr.ToString(first.Name))
	a.Equal(string(mediaconnecttypes.GatewayStateActive), first.State)
	a.Equal("test", first.Tags["Environment"])

	second := resources[1].(*MediaConnectGateway)
	a.Equal("name-2", second.String())

	mockSvc.AssertExpectations(t)
}

func Test_Mock_MediaConnectGateway_Remove(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockMediaConnectGatewayClient)

	resource := MediaConnectGateway{
		svc: mockSvc,
		ARN: ptr.String("arn-1"),
	}

	mockSvc.On("DeleteGateway", mock.Anything, &mediaconnect.DeleteGatewayInput{
		GatewayArn: resource.ARN,
	}).Return(&mediaconnect.DeleteGatewayOutput{}, nil)

	err := resource.Remove(context.TODO())
	a.Nil(err)
	mockSvc.AssertExpectations(t)
}

func Test_MediaConnectGateway_Properties(t *testing.T) {
	a := assert.New(t)

	resource := MediaConnectGateway{
		ARN:   ptr.String("arn-1"),
		Name:  ptr.String("name-1"),
		State: string(mediaconnecttypes.GatewayStateActive),
		Tags:  map[string]string{"Environment": "test"},
	}

	props := resource.Properties()
	a.Equal("arn-1", props.Get("ARN"))
	a.Equal("name-1", props.Get("Name"))
	a.Equal(string(mediaconnecttypes.GatewayStateActive), props.Get("State"))
	a.Equal("test", props.Get("tag:Environment"))
}

func Test_MediaConnectGateway_String(t *testing.T) {
	a := assert.New(t)

	resource := MediaConnectGateway{
		Name: ptr.String("name-1"),
	}

	a.Equal("name-1", resource.String())
}

func Test_MediaConnectGateway_Filter(t *testing.T) {
	cases := []struct {
		name      string
		resource  MediaConnectGateway
		expectErr bool
	}{
		{
			name:      "MediaConnectGateway active",
			resource:  MediaConnectGateway{State: string(mediaconnecttypes.GatewayStateActive)},
			expectErr: false,
		},
		{
			name:      "MediaConnectGateway deleting",
			resource:  MediaConnectGateway{State: string(mediaconnecttypes.GatewayStateDeleting)},
			expectErr: true,
		},
		{
			name:      "MediaConnectGateway deleted",
			resource:  MediaConnectGateway{State: string(mediaconnecttypes.GatewayStateDeleted)},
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

func Test_MediaConnectGateway_DependsOn(t *testing.T) {
	a := assert.New(t)

	resource := MediaConnectGateway{}
	a.Equal([]string{
		MediaConnectGatewayInstanceResource,
		MediaConnectBridgeResource,
	}, resource.DependsOn())
}
