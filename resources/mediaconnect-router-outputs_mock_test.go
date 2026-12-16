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

type mockMediaConnectRouterOutputClient struct {
	mock.Mock
}

func (m *mockMediaConnectRouterOutputClient) ListRouterOutputs(ctx context.Context,
	params *mediaconnect.ListRouterOutputsInput, _ ...func(*mediaconnect.Options),
) (*mediaconnect.ListRouterOutputsOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*mediaconnect.ListRouterOutputsOutput), args.Error(1)
}

func (m *mockMediaConnectRouterOutputClient) DeleteRouterOutput(ctx context.Context,
	params *mediaconnect.DeleteRouterOutputInput, _ ...func(*mediaconnect.Options),
) (*mediaconnect.DeleteRouterOutputOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*mediaconnect.DeleteRouterOutputOutput), args.Error(1)
}

func Test_Mock_MediaConnectRouterOutput_List(t *testing.T) {
	a := assert.New(t)
	testTime := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	mockSvc := new(mockMediaConnectRouterOutputClient)

	mockSvc.On("ListRouterOutputs", mock.Anything, mock.MatchedBy(func(in *mediaconnect.ListRouterOutputsInput) bool {
		return in.NextToken == nil
	})).Return(&mediaconnect.ListRouterOutputsOutput{
		RouterOutputs: []mediaconnecttypes.ListedRouterOutput{
			{
				Arn:        ptr.String("arn-1"),
				Id:         ptr.String("id-1"),
				Name:       ptr.String("name-1"),
				State:      mediaconnecttypes.RouterOutputStateStandby,
				OutputType: mediaconnecttypes.RouterOutputTypeStandard,
				RegionName: ptr.String("us-east-2"),
				CreatedAt:  &testTime,
			},
		},
		NextToken: ptr.String(mockNextPageToken),
	}, nil).Once()

	mockSvc.On("ListRouterOutputs", mock.Anything, mock.MatchedBy(func(in *mediaconnect.ListRouterOutputsInput) bool {
		return ptr.ToString(in.NextToken) == mockNextPageToken
	})).Return(&mediaconnect.ListRouterOutputsOutput{
		RouterOutputs: []mediaconnecttypes.ListedRouterOutput{
			{
				Arn:        ptr.String("arn-2"),
				Id:         ptr.String("id-2"),
				Name:       ptr.String("name-2"),
				State:      mediaconnecttypes.RouterOutputStateStandby,
				OutputType: mediaconnecttypes.RouterOutputTypeStandard,
				RegionName: ptr.String("us-east-2"),
				CreatedAt:  &testTime,
			},
		},
	}, nil).Once()

	lister := MediaConnectRouterOutputLister{mockSvc: mockSvc}

	resources, err := lister.List(context.TODO(), testListerOpts)
	a.Nil(err)
	a.Len(resources, 2)

	first := resources[0].(*MediaConnectRouterOutput)
	a.Equal("arn-1", ptr.ToString(first.ARN))
	a.Equal("id-1", ptr.ToString(first.ID))
	a.Equal("name-1", ptr.ToString(first.Name))
	a.Equal(string(mediaconnecttypes.RouterOutputStateStandby), first.State)
	a.Equal(string(mediaconnecttypes.RouterOutputTypeStandard), first.OutputType)
	a.Equal("us-east-2", ptr.ToString(first.RegionName))

	second := resources[1].(*MediaConnectRouterOutput)
	a.Equal("name-2", second.String())

	mockSvc.AssertExpectations(t)
}

func Test_Mock_MediaConnectRouterOutput_Remove(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockMediaConnectRouterOutputClient)

	resource := MediaConnectRouterOutput{
		svc: mockSvc,
		ARN: ptr.String("arn-1"),
	}

	mockSvc.On("DeleteRouterOutput", mock.Anything, &mediaconnect.DeleteRouterOutputInput{
		Arn: resource.ARN,
	}).Return(&mediaconnect.DeleteRouterOutputOutput{}, nil)

	err := resource.Remove(context.TODO())
	a.Nil(err)
	mockSvc.AssertExpectations(t)
}

func Test_MediaConnectRouterOutput_Properties(t *testing.T) {
	a := assert.New(t)
	testTime := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)

	resource := MediaConnectRouterOutput{
		ARN:        ptr.String("arn-1"),
		ID:         ptr.String("id-1"),
		Name:       ptr.String("name-1"),
		State:      string(mediaconnecttypes.RouterOutputStateStandby),
		OutputType: string(mediaconnecttypes.RouterOutputTypeStandard),
		RegionName: ptr.String("us-east-2"),
		CreatedAt:  &testTime,
	}

	props := resource.Properties()
	a.Equal("arn-1", props.Get("ARN"))
	a.Equal("id-1", props.Get("ID"))
	a.Equal("name-1", props.Get("Name"))
	a.Equal(string(mediaconnecttypes.RouterOutputStateStandby), props.Get("State"))
	a.Equal(string(mediaconnecttypes.RouterOutputTypeStandard), props.Get("OutputType"))
	a.Equal("us-east-2", props.Get("RegionName"))
	a.Equal(testTime.Format(time.RFC3339), props.Get("CreatedAt"))
}

func Test_MediaConnectRouterOutput_String(t *testing.T) {
	a := assert.New(t)

	resource := MediaConnectRouterOutput{
		Name: ptr.String("name-1"),
	}

	a.Equal("name-1", resource.String())
}

func Test_MediaConnectRouterOutput_Filter(t *testing.T) {
	cases := []struct {
		name      string
		resource  MediaConnectRouterOutput
		expectErr bool
	}{
		{
			name:      "MediaConnectRouterOutput standby",
			resource:  MediaConnectRouterOutput{State: string(mediaconnecttypes.RouterOutputStateStandby)},
			expectErr: false,
		},
		{
			name:      "MediaConnectRouterOutput deleting",
			resource:  MediaConnectRouterOutput{State: string(mediaconnecttypes.RouterOutputStateDeleting)},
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
