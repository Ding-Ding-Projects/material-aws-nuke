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

type mockMediaConnectFlowClient struct {
	mock.Mock
}

func (m *mockMediaConnectFlowClient) ListFlows(ctx context.Context,
	params *mediaconnect.ListFlowsInput, _ ...func(*mediaconnect.Options),
) (*mediaconnect.ListFlowsOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*mediaconnect.ListFlowsOutput), args.Error(1)
}

func (m *mockMediaConnectFlowClient) ListTagsForResource(ctx context.Context,
	params *mediaconnect.ListTagsForResourceInput, _ ...func(*mediaconnect.Options),
) (*mediaconnect.ListTagsForResourceOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*mediaconnect.ListTagsForResourceOutput), args.Error(1)
}

func (m *mockMediaConnectFlowClient) DeleteFlow(ctx context.Context,
	params *mediaconnect.DeleteFlowInput, _ ...func(*mediaconnect.Options),
) (*mediaconnect.DeleteFlowOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*mediaconnect.DeleteFlowOutput), args.Error(1)
}

func (m *mockMediaConnectFlowClient) StopFlow(ctx context.Context,
	params *mediaconnect.StopFlowInput, _ ...func(*mediaconnect.Options),
) (*mediaconnect.StopFlowOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*mediaconnect.StopFlowOutput), args.Error(1)
}

func Test_Mock_MediaConnectFlow_List(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockMediaConnectFlowClient)

	mockSvc.On("ListFlows", mock.Anything, mock.MatchedBy(func(in *mediaconnect.ListFlowsInput) bool {
		return in.NextToken == nil
	})).Return(&mediaconnect.ListFlowsOutput{
		Flows: []mediaconnecttypes.ListedFlow{
			{
				FlowArn:          ptr.String("arn-1"),
				Name:             ptr.String("name-1"),
				Status:           mediaconnecttypes.StatusStandby,
				SourceType:       mediaconnecttypes.SourceTypeOwned,
				AvailabilityZone: ptr.String("us-east-2a"),
				Description:      ptr.String("description-1"),
			},
		},
		NextToken: ptr.String(mockNextPageToken),
	}, nil).Once()

	mockSvc.On("ListFlows", mock.Anything, mock.MatchedBy(func(in *mediaconnect.ListFlowsInput) bool {
		return ptr.ToString(in.NextToken) == mockNextPageToken
	})).Return(&mediaconnect.ListFlowsOutput{
		Flows: []mediaconnecttypes.ListedFlow{
			{
				FlowArn:          ptr.String("arn-2"),
				Name:             ptr.String("name-2"),
				Status:           mediaconnecttypes.StatusStandby,
				SourceType:       mediaconnecttypes.SourceTypeOwned,
				AvailabilityZone: ptr.String("us-east-2a"),
				Description:      ptr.String("description-2"),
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

	lister := MediaConnectFlowLister{mockSvc: mockSvc}

	resources, err := lister.List(context.TODO(), testListerOpts)
	a.Nil(err)
	a.Len(resources, 2)

	first := resources[0].(*MediaConnectFlow)
	a.Equal("arn-1", ptr.ToString(first.ARN))
	a.Equal("name-1", ptr.ToString(first.Name))
	a.Equal(string(mediaconnecttypes.StatusStandby), first.Status)
	a.Equal(string(mediaconnecttypes.SourceTypeOwned), first.SourceType)
	a.Equal("us-east-2a", ptr.ToString(first.AvailabilityZone))
	a.Equal("description-1", ptr.ToString(first.Description))
	a.Equal("test", first.Tags["Environment"])

	second := resources[1].(*MediaConnectFlow)
	a.Equal("name-2", second.String())

	mockSvc.AssertExpectations(t)
}

func Test_Mock_MediaConnectFlow_Remove(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockMediaConnectFlowClient)

	resource := MediaConnectFlow{
		svc:    mockSvc,
		ARN:    ptr.String("arn-1"),
		Status: string(mediaconnecttypes.StatusStandby),
	}

	mockSvc.On("DeleteFlow", mock.Anything, &mediaconnect.DeleteFlowInput{
		FlowArn: resource.ARN,
	}).Return(&mediaconnect.DeleteFlowOutput{}, nil)

	err := resource.Remove(context.TODO())
	a.Nil(err)
	mockSvc.AssertExpectations(t)
}

func Test_MediaConnectFlow_Properties(t *testing.T) {
	a := assert.New(t)

	resource := MediaConnectFlow{
		ARN:              ptr.String("arn-1"),
		Name:             ptr.String("name-1"),
		Status:           string(mediaconnecttypes.StatusStandby),
		SourceType:       string(mediaconnecttypes.SourceTypeOwned),
		AvailabilityZone: ptr.String("us-east-2a"),
		Description:      ptr.String("description-1"),
		Tags:             map[string]string{"Environment": "test"},
	}

	props := resource.Properties()
	a.Equal("arn-1", props.Get("ARN"))
	a.Equal("name-1", props.Get("Name"))
	a.Equal(string(mediaconnecttypes.StatusStandby), props.Get("Status"))
	a.Equal(string(mediaconnecttypes.SourceTypeOwned), props.Get("SourceType"))
	a.Equal("us-east-2a", props.Get("AvailabilityZone"))
	a.Equal("description-1", props.Get("Description"))
	a.Equal("test", props.Get("tag:Environment"))
}

func Test_MediaConnectFlow_String(t *testing.T) {
	a := assert.New(t)

	resource := MediaConnectFlow{
		Name: ptr.String("name-1"),
	}

	a.Equal("name-1", resource.String())
}

func Test_MediaConnectFlow_Filter(t *testing.T) {
	cases := []struct {
		name      string
		resource  MediaConnectFlow
		expectErr bool
	}{
		{
			name:      "MediaConnectFlow standby",
			resource:  MediaConnectFlow{Status: string(mediaconnecttypes.StatusStandby)},
			expectErr: false,
		},
		{
			name:      "MediaConnectFlow deleting",
			resource:  MediaConnectFlow{Status: string(mediaconnecttypes.StatusDeleting)},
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

func Test_Mock_MediaConnectFlow_Remove_Active(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockMediaConnectFlowClient)

	resource := MediaConnectFlow{
		svc:    mockSvc,
		ARN:    ptr.String("arn:aws:mediaconnect:us-east-2:012345678901:flow:1:flow-1"),
		Status: "ACTIVE",
	}

	mockSvc.On("StopFlow", mock.Anything, &mediaconnect.StopFlowInput{
		FlowArn: resource.ARN,
	}).Return(&mediaconnect.StopFlowOutput{}, nil).Once()

	mockSvc.On("DeleteFlow", mock.Anything, &mediaconnect.DeleteFlowInput{
		FlowArn: resource.ARN,
	}).Return(&mediaconnect.DeleteFlowOutput{}, nil).Twice()

	a.Nil(resource.Remove(context.TODO()))
	a.True(resource.stopRequested)

	// A retried removal must not stop the flow a second time.
	a.Nil(resource.Remove(context.TODO()))
	mockSvc.AssertExpectations(t)
}
