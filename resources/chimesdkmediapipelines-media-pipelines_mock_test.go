package resources

import (
	"context"
	"testing"

	"github.com/gotidy/ptr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"github.com/aws/aws-sdk-go-v2/service/chimesdkmediapipelines"
	mediapipelinestypes "github.com/aws/aws-sdk-go-v2/service/chimesdkmediapipelines/types"
)

type mockChimeSDKMediaPipelineClient struct {
	mock.Mock
}

func (m *mockChimeSDKMediaPipelineClient) ListMediaPipelines(ctx context.Context,
	params *chimesdkmediapipelines.ListMediaPipelinesInput,
	_ ...func(*chimesdkmediapipelines.Options)) (*chimesdkmediapipelines.ListMediaPipelinesOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*chimesdkmediapipelines.ListMediaPipelinesOutput), args.Error(1)
}

func (m *mockChimeSDKMediaPipelineClient) DeleteMediaPipeline(ctx context.Context,
	params *chimesdkmediapipelines.DeleteMediaPipelineInput,
	_ ...func(*chimesdkmediapipelines.Options)) (*chimesdkmediapipelines.DeleteMediaPipelineOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*chimesdkmediapipelines.DeleteMediaPipelineOutput), args.Error(1)
}

func Test_Mock_ChimeSDKMediaPipeline_List(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockChimeSDKMediaPipelineClient)

	mockSvc.On("ListMediaPipelines", mock.Anything, mock.MatchedBy(func(in *chimesdkmediapipelines.ListMediaPipelinesInput) bool {
		return in.NextToken == nil
	})).Return(&chimesdkmediapipelines.ListMediaPipelinesOutput{
		MediaPipelines: []mediapipelinestypes.MediaPipelineSummary{
			{MediaPipelineId: ptr.String("mp-1"), MediaPipelineArn: ptr.String("arn:aws:chime:us-east-1:123456789012:media-pipeline/mp-1")},
		},
		NextToken: ptr.String(mockNextPageToken),
	}, nil).Once()

	mockSvc.On("ListMediaPipelines", mock.Anything, mock.MatchedBy(func(in *chimesdkmediapipelines.ListMediaPipelinesInput) bool {
		return in.NextToken != nil && *in.NextToken == mockNextPageToken
	})).Return(&chimesdkmediapipelines.ListMediaPipelinesOutput{
		MediaPipelines: []mediapipelinestypes.MediaPipelineSummary{
			{MediaPipelineId: ptr.String("mp-2")},
		},
	}, nil).Once()

	lister := ChimeSDKMediaPipelineLister{mockSvc: mockSvc}
	resources, err := lister.List(context.TODO(), testListerOpts)
	a.Nil(err)
	a.Len(resources, 2)
	a.Equal("mp-1", resources[0].(*ChimeSDKMediaPipeline).String())
	a.Equal("mp-2", resources[1].(*ChimeSDKMediaPipeline).String())
	mockSvc.AssertExpectations(t)
}

func Test_Mock_ChimeSDKMediaPipeline_Remove(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockChimeSDKMediaPipelineClient)

	mockSvc.On("DeleteMediaPipeline", mock.Anything, &chimesdkmediapipelines.DeleteMediaPipelineInput{
		MediaPipelineId: ptr.String("mp-1"),
	}).Return(&chimesdkmediapipelines.DeleteMediaPipelineOutput{}, nil)

	r := ChimeSDKMediaPipeline{svc: mockSvc, ID: ptr.String("mp-1")}
	a.Nil(r.Remove(context.TODO()))
	mockSvc.AssertExpectations(t)
}

func Test_ChimeSDKMediaPipeline_Properties(t *testing.T) {
	a := assert.New(t)

	r := ChimeSDKMediaPipeline{
		ID:  ptr.String("mp-1"),
		ARN: ptr.String("arn:aws:chime:us-east-1:123456789012:media-pipeline/mp-1"),
	}

	props := r.Properties()
	a.Equal("mp-1", props.Get("ID"))
	a.Equal("arn:aws:chime:us-east-1:123456789012:media-pipeline/mp-1", props.Get("ARN"))
	a.Equal("mp-1", r.String())
}
