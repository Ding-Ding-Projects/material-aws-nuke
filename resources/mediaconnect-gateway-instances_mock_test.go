package resources

import (
	"context"
	"testing"

	"github.com/gotidy/ptr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/mediaconnect"
	mediaconnecttypes "github.com/aws/aws-sdk-go-v2/service/mediaconnect/types"
)

type mockMediaConnectGatewayInstanceClient struct {
	mock.Mock
}

func (m *mockMediaConnectGatewayInstanceClient) ListGatewayInstances(ctx context.Context,
	params *mediaconnect.ListGatewayInstancesInput, _ ...func(*mediaconnect.Options),
) (*mediaconnect.ListGatewayInstancesOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*mediaconnect.ListGatewayInstancesOutput), args.Error(1)
}

func (m *mockMediaConnectGatewayInstanceClient) DeregisterGatewayInstance(ctx context.Context,
	params *mediaconnect.DeregisterGatewayInstanceInput, _ ...func(*mediaconnect.Options),
) (*mediaconnect.DeregisterGatewayInstanceOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*mediaconnect.DeregisterGatewayInstanceOutput), args.Error(1)
}

func Test_Mock_MediaConnectGatewayInstance_List(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockMediaConnectGatewayInstanceClient)

	mockSvc.On("ListGatewayInstances", mock.Anything, mock.MatchedBy(func(in *mediaconnect.ListGatewayInstancesInput) bool {
		return in.NextToken == nil
	})).Return(&mediaconnect.ListGatewayInstancesOutput{
		Instances: []mediaconnecttypes.ListedGatewayInstance{
			{
				GatewayInstanceArn: ptr.String("arn-1"),
				InstanceId:         ptr.String("instanceid-1"),
				GatewayArn:         ptr.String("gatewayarn-1"),
				InstanceState:      mediaconnecttypes.InstanceStateActive,
			},
		},
		NextToken: ptr.String(mockNextPageToken),
	}, nil).Once()

	mockSvc.On("ListGatewayInstances", mock.Anything, mock.MatchedBy(func(in *mediaconnect.ListGatewayInstancesInput) bool {
		return ptr.ToString(in.NextToken) == mockNextPageToken
	})).Return(&mediaconnect.ListGatewayInstancesOutput{
		Instances: []mediaconnecttypes.ListedGatewayInstance{
			{
				GatewayInstanceArn: ptr.String("arn-2"),
				InstanceId:         ptr.String("instanceid-2"),
				GatewayArn:         ptr.String("gatewayarn-2"),
				InstanceState:      mediaconnecttypes.InstanceStateActive,
			},
		},
	}, nil).Once()

	lister := MediaConnectGatewayInstanceLister{mockSvc: mockSvc}

	resources, err := lister.List(context.TODO(), testListerOpts)
	a.Nil(err)
	a.Len(resources, 2)

	first := resources[0].(*MediaConnectGatewayInstance)
	a.Equal("arn-1", ptr.ToString(first.ARN))
	a.Equal("instanceid-1", ptr.ToString(first.InstanceID))
	a.Equal("gatewayarn-1", ptr.ToString(first.GatewayARN))
	a.Equal(string(mediaconnecttypes.InstanceStateActive), first.State)

	second := resources[1].(*MediaConnectGatewayInstance)
	a.Equal("instanceid-2", second.String())

	mockSvc.AssertExpectations(t)
}

func Test_Mock_MediaConnectGatewayInstance_Remove(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockMediaConnectGatewayInstanceClient)

	resource := MediaConnectGatewayInstance{
		svc: mockSvc,
		ARN: ptr.String("arn-1"),
	}

	mockSvc.On("DeregisterGatewayInstance", mock.Anything, &mediaconnect.DeregisterGatewayInstanceInput{
		GatewayInstanceArn: resource.ARN,
		Force:              aws.Bool(true),
	}).Return(&mediaconnect.DeregisterGatewayInstanceOutput{}, nil)

	err := resource.Remove(context.TODO())
	a.Nil(err)
	mockSvc.AssertExpectations(t)
}

func Test_MediaConnectGatewayInstance_Properties(t *testing.T) {
	a := assert.New(t)

	resource := MediaConnectGatewayInstance{
		ARN:        ptr.String("arn-1"),
		InstanceID: ptr.String("instanceid-1"),
		GatewayARN: ptr.String("gatewayarn-1"),
		State:      string(mediaconnecttypes.InstanceStateActive),
	}

	props := resource.Properties()
	a.Equal("arn-1", props.Get("ARN"))
	a.Equal("instanceid-1", props.Get("InstanceID"))
	a.Equal("gatewayarn-1", props.Get("GatewayARN"))
	a.Equal(string(mediaconnecttypes.InstanceStateActive), props.Get("State"))
}

func Test_MediaConnectGatewayInstance_String(t *testing.T) {
	a := assert.New(t)

	resource := MediaConnectGatewayInstance{
		InstanceID: ptr.String("instanceid-1"),
	}

	a.Equal("instanceid-1", resource.String())
}

func Test_MediaConnectGatewayInstance_Filter(t *testing.T) {
	cases := []struct {
		name      string
		resource  MediaConnectGatewayInstance
		expectErr bool
	}{
		{
			name:      "MediaConnectGatewayInstance active",
			resource:  MediaConnectGatewayInstance{State: string(mediaconnecttypes.InstanceStateActive)},
			expectErr: false,
		},
		{
			name:      "MediaConnectGatewayInstance deregistering",
			resource:  MediaConnectGatewayInstance{State: string(mediaconnecttypes.InstanceStateDeregistering)},
			expectErr: true,
		},
		{
			name:      "MediaConnectGatewayInstance deregistered",
			resource:  MediaConnectGatewayInstance{State: string(mediaconnecttypes.InstanceStateDeregistered)},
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

func Test_MediaConnectGatewayInstance_DependsOn(t *testing.T) {
	a := assert.New(t)

	resource := MediaConnectGatewayInstance{}
	a.Equal([]string{
		MediaConnectBridgeResource,
	}, resource.DependsOn())
}
