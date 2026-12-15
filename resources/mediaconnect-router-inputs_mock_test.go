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

type mockMediaConnectRouterInputClient struct {
	mock.Mock
}

func (m *mockMediaConnectRouterInputClient) ListRouterInputs(ctx context.Context,
	params *mediaconnect.ListRouterInputsInput, _ ...func(*mediaconnect.Options),
) (*mediaconnect.ListRouterInputsOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*mediaconnect.ListRouterInputsOutput), args.Error(1)
}

func (m *mockMediaConnectRouterInputClient) DeleteRouterInput(ctx context.Context,
	params *mediaconnect.DeleteRouterInputInput, _ ...func(*mediaconnect.Options),
) (*mediaconnect.DeleteRouterInputOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*mediaconnect.DeleteRouterInputOutput), args.Error(1)
}

func Test_Mock_MediaConnectRouterInput_List(t *testing.T) {
	a := assert.New(t)
	testTime := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	mockSvc := new(mockMediaConnectRouterInputClient)

	mockSvc.On("ListRouterInputs", mock.Anything, mock.MatchedBy(func(in *mediaconnect.ListRouterInputsInput) bool {
		return in.NextToken == nil
	})).Return(&mediaconnect.ListRouterInputsOutput{
		RouterInputs: []mediaconnecttypes.ListedRouterInput{
			{
				Arn:        ptr.String("arn-1"),
				Id:         ptr.String("id-1"),
				Name:       ptr.String("name-1"),
				State:      mediaconnecttypes.RouterInputStateStandby,
				InputType:  mediaconnecttypes.RouterInputTypeStandard,
				RegionName: ptr.String("us-east-2"),
				CreatedAt:  &testTime,
			},
		},
		NextToken: ptr.String(mockNextPageToken),
	}, nil).Once()

	mockSvc.On("ListRouterInputs", mock.Anything, mock.MatchedBy(func(in *mediaconnect.ListRouterInputsInput) bool {
		return ptr.ToString(in.NextToken) == mockNextPageToken
	})).Return(&mediaconnect.ListRouterInputsOutput{
		RouterInputs: []mediaconnecttypes.ListedRouterInput{
			{
				Arn:        ptr.String("arn-2"),
				Id:         ptr.String("id-2"),
				Name:       ptr.String("name-2"),
				State:      mediaconnecttypes.RouterInputStateStandby,
				InputType:  mediaconnecttypes.RouterInputTypeStandard,
				RegionName: ptr.String("us-east-2"),
				CreatedAt:  &testTime,
			},
		},
	}, nil).Once()

	lister := MediaConnectRouterInputLister{mockSvc: mockSvc}

	resources, err := lister.List(context.TODO(), testListerOpts)
	a.Nil(err)
	a.Len(resources, 2)

	first := resources[0].(*MediaConnectRouterInput)
	a.Equal("arn-1", ptr.ToString(first.ARN))
	a.Equal("id-1", ptr.ToString(first.ID))
	a.Equal("name-1", ptr.ToString(first.Name))
	a.Equal(string(mediaconnecttypes.RouterInputStateStandby), first.State)
	a.Equal(string(mediaconnecttypes.RouterInputTypeStandard), first.InputType)
	a.Equal("us-east-2", ptr.ToString(first.RegionName))

	second := resources[1].(*MediaConnectRouterInput)
	a.Equal("name-2", second.String())

	mockSvc.AssertExpectations(t)
}

func Test_Mock_MediaConnectRouterInput_Remove(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockMediaConnectRouterInputClient)

	resource := MediaConnectRouterInput{
		svc: mockSvc,
		ARN: ptr.String("arn-1"),
	}

	mockSvc.On("DeleteRouterInput", mock.Anything, &mediaconnect.DeleteRouterInputInput{
		Arn: resource.ARN,
	}).Return(&mediaconnect.DeleteRouterInputOutput{}, nil)

	err := resource.Remove(context.TODO())
	a.Nil(err)
	mockSvc.AssertExpectations(t)
}

func Test_MediaConnectRouterInput_Properties(t *testing.T) {
	a := assert.New(t)
	testTime := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)

	resource := MediaConnectRouterInput{
		ARN:        ptr.String("arn-1"),
		ID:         ptr.String("id-1"),
		Name:       ptr.String("name-1"),
		State:      string(mediaconnecttypes.RouterInputStateStandby),
		InputType:  string(mediaconnecttypes.RouterInputTypeStandard),
		RegionName: ptr.String("us-east-2"),
		CreatedAt:  &testTime,
	}

	props := resource.Properties()
	a.Equal("arn-1", props.Get("ARN"))
	a.Equal("id-1", props.Get("ID"))
	a.Equal("name-1", props.Get("Name"))
	a.Equal(string(mediaconnecttypes.RouterInputStateStandby), props.Get("State"))
	a.Equal(string(mediaconnecttypes.RouterInputTypeStandard), props.Get("InputType"))
	a.Equal("us-east-2", props.Get("RegionName"))
	a.Equal(testTime.Format(time.RFC3339), props.Get("CreatedAt"))
}

func Test_MediaConnectRouterInput_String(t *testing.T) {
	a := assert.New(t)

	resource := MediaConnectRouterInput{
		Name: ptr.String("name-1"),
	}

	a.Equal("name-1", resource.String())
}

func Test_MediaConnectRouterInput_Filter(t *testing.T) {
	cases := []struct {
		name      string
		resource  MediaConnectRouterInput
		expectErr bool
	}{
		{
			name:      "MediaConnectRouterInput standby",
			resource:  MediaConnectRouterInput{State: string(mediaconnecttypes.RouterInputStateStandby)},
			expectErr: false,
		},
		{
			name:      "MediaConnectRouterInput deleting",
			resource:  MediaConnectRouterInput{State: string(mediaconnecttypes.RouterInputStateDeleting)},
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

func Test_Mock_MediaConnectRouterInput_List_OtherRegion(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockMediaConnectRouterInputClient)

	mockSvc.On("ListRouterInputs", mock.Anything, mock.Anything).Return(&mediaconnect.ListRouterInputsOutput{
		RouterInputs: []mediaconnecttypes.ListedRouterInput{
			{Arn: ptr.String("arn-1"), Name: ptr.String("local"), RegionName: ptr.String("us-east-2")},
			{Arn: ptr.String("arn-2"), Name: ptr.String("remote"), RegionName: ptr.String("eu-west-1")},
		},
	}, nil)

	lister := MediaConnectRouterInputLister{mockSvc: mockSvc}

	resources, err := lister.List(context.TODO(), testListerOpts)
	a.Nil(err)
	a.Len(resources, 1)
	a.Equal("local", resources[0].(*MediaConnectRouterInput).String())
}
