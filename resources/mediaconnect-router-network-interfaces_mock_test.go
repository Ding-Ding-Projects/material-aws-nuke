package resources

import (
	"context"
	"testing"
	"time"

	"github.com/gotidy/ptr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"github.com/aws/aws-sdk-go-v2/service/mediaconnect"
	mediaconnecttypes "github.com/aws/aws-sdk-go-v2/service/mediaconnect/types"
)

type mockMediaConnectRouterNetworkInterfaceClient struct {
	mock.Mock
}

func (m *mockMediaConnectRouterNetworkInterfaceClient) ListRouterNetworkInterfaces(ctx context.Context,
	params *mediaconnect.ListRouterNetworkInterfacesInput, _ ...func(*mediaconnect.Options),
) (*mediaconnect.ListRouterNetworkInterfacesOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*mediaconnect.ListRouterNetworkInterfacesOutput), args.Error(1)
}

func (m *mockMediaConnectRouterNetworkInterfaceClient) DeleteRouterNetworkInterface(ctx context.Context,
	params *mediaconnect.DeleteRouterNetworkInterfaceInput, _ ...func(*mediaconnect.Options),
) (*mediaconnect.DeleteRouterNetworkInterfaceOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*mediaconnect.DeleteRouterNetworkInterfaceOutput), args.Error(1)
}

func Test_Mock_MediaConnectRouterNetworkInterface_List(t *testing.T) {
	a := assert.New(t)
	testTime := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	mockSvc := new(mockMediaConnectRouterNetworkInterfaceClient)

	mockSvc.On("ListRouterNetworkInterfaces", mock.Anything, mock.MatchedBy(func(in *mediaconnect.ListRouterNetworkInterfacesInput) bool {
		return in.NextToken == nil
	})).Return(&mediaconnect.ListRouterNetworkInterfacesOutput{
		RouterNetworkInterfaces: []mediaconnecttypes.ListedRouterNetworkInterface{
			{
				Arn:                  ptr.String("arn-1"),
				Id:                   ptr.String("id-1"),
				Name:                 ptr.String("name-1"),
				State:                mediaconnecttypes.RouterNetworkInterfaceStateActive,
				NetworkInterfaceType: mediaconnecttypes.RouterNetworkInterfaceTypePublic,
				RegionName:           ptr.String("us-east-2"),
				CreatedAt:            &testTime,
			},
		},
		NextToken: ptr.String(mockNextPageToken),
	}, nil).Once()

	mockSvc.On("ListRouterNetworkInterfaces", mock.Anything, mock.MatchedBy(func(in *mediaconnect.ListRouterNetworkInterfacesInput) bool {
		return ptr.ToString(in.NextToken) == mockNextPageToken
	})).Return(&mediaconnect.ListRouterNetworkInterfacesOutput{
		RouterNetworkInterfaces: []mediaconnecttypes.ListedRouterNetworkInterface{
			{
				Arn:                  ptr.String("arn-2"),
				Id:                   ptr.String("id-2"),
				Name:                 ptr.String("name-2"),
				State:                mediaconnecttypes.RouterNetworkInterfaceStateActive,
				NetworkInterfaceType: mediaconnecttypes.RouterNetworkInterfaceTypePublic,
				RegionName:           ptr.String("us-east-2"),
				CreatedAt:            &testTime,
			},
		},
	}, nil).Once()

	lister := MediaConnectRouterNetworkInterfaceLister{mockSvc: mockSvc}

	resources, err := lister.List(context.TODO(), testListerOpts)
	a.Nil(err)
	a.Len(resources, 2)

	first := resources[0].(*MediaConnectRouterNetworkInterface)
	a.Equal("arn-1", ptr.ToString(first.ARN))
	a.Equal("id-1", ptr.ToString(first.ID))
	a.Equal("name-1", ptr.ToString(first.Name))
	a.Equal(string(mediaconnecttypes.RouterNetworkInterfaceStateActive), first.State)
	a.Equal(string(mediaconnecttypes.RouterNetworkInterfaceTypePublic), first.NetworkInterfaceType)
	a.Equal("us-east-2", ptr.ToString(first.RegionName))

	second := resources[1].(*MediaConnectRouterNetworkInterface)
	a.Equal("name-2", second.String())

	mockSvc.AssertExpectations(t)
}

func Test_Mock_MediaConnectRouterNetworkInterface_Remove(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockMediaConnectRouterNetworkInterfaceClient)

	resource := MediaConnectRouterNetworkInterface{
		svc: mockSvc,
		ARN: ptr.String("arn-1"),
	}

	mockSvc.On("DeleteRouterNetworkInterface", mock.Anything, &mediaconnect.DeleteRouterNetworkInterfaceInput{
		Arn: resource.ARN,
	}).Return(&mediaconnect.DeleteRouterNetworkInterfaceOutput{}, nil)

	err := resource.Remove(context.TODO())
	a.Nil(err)
	mockSvc.AssertExpectations(t)
}

func Test_MediaConnectRouterNetworkInterface_Properties(t *testing.T) {
	a := assert.New(t)
	testTime := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)

	resource := MediaConnectRouterNetworkInterface{
		ARN:                  ptr.String("arn-1"),
		ID:                   ptr.String("id-1"),
		Name:                 ptr.String("name-1"),
		State:                string(mediaconnecttypes.RouterNetworkInterfaceStateActive),
		NetworkInterfaceType: string(mediaconnecttypes.RouterNetworkInterfaceTypePublic),
		RegionName:           ptr.String("us-east-2"),
		CreatedAt:            &testTime,
	}

	props := resource.Properties()
	a.Equal("arn-1", props.Get("ARN"))
	a.Equal("id-1", props.Get("ID"))
	a.Equal("name-1", props.Get("Name"))
	a.Equal(string(mediaconnecttypes.RouterNetworkInterfaceStateActive), props.Get("State"))
	a.Equal(string(mediaconnecttypes.RouterNetworkInterfaceTypePublic), props.Get("NetworkInterfaceType"))
	a.Equal("us-east-2", props.Get("RegionName"))
	a.Equal(testTime.Format(time.RFC3339), props.Get("CreatedAt"))
}

func Test_MediaConnectRouterNetworkInterface_String(t *testing.T) {
	a := assert.New(t)

	resource := MediaConnectRouterNetworkInterface{
		Name: ptr.String("name-1"),
	}

	a.Equal("name-1", resource.String())
}

func Test_MediaConnectRouterNetworkInterface_Filter(t *testing.T) {
	cases := []struct {
		name      string
		resource  MediaConnectRouterNetworkInterface
		expectErr bool
	}{
		{
			name:      "MediaConnectRouterNetworkInterface active",
			resource:  MediaConnectRouterNetworkInterface{State: string(mediaconnecttypes.RouterNetworkInterfaceStateActive)},
			expectErr: false,
		},
		{
			name:      "MediaConnectRouterNetworkInterface deleting",
			resource:  MediaConnectRouterNetworkInterface{State: string(mediaconnecttypes.RouterNetworkInterfaceStateDeleting)},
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

func Test_MediaConnectRouterNetworkInterface_DependsOn(t *testing.T) {
	a := assert.New(t)

	resource := MediaConnectRouterNetworkInterface{}
	a.Equal([]string{
		MediaConnectRouterInputResource,
		MediaConnectRouterOutputResource,
	}, resource.DependsOn())
}
