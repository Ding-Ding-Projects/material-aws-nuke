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

type mockChimeSDKMediaPipelineKinesisVideoStreamPoolClient struct {
	mock.Mock
}

func (m *mockChimeSDKMediaPipelineKinesisVideoStreamPoolClient) ListMediaPipelineKinesisVideoStreamPools(ctx context.Context,
	params *chimesdkmediapipelines.ListMediaPipelineKinesisVideoStreamPoolsInput,
	_ ...func(*chimesdkmediapipelines.Options)) (*chimesdkmediapipelines.ListMediaPipelineKinesisVideoStreamPoolsOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*chimesdkmediapipelines.ListMediaPipelineKinesisVideoStreamPoolsOutput), args.Error(1)
}

func (m *mockChimeSDKMediaPipelineKinesisVideoStreamPoolClient) DeleteMediaPipelineKinesisVideoStreamPool(ctx context.Context,
	params *chimesdkmediapipelines.DeleteMediaPipelineKinesisVideoStreamPoolInput,
	_ ...func(*chimesdkmediapipelines.Options)) (*chimesdkmediapipelines.DeleteMediaPipelineKinesisVideoStreamPoolOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*chimesdkmediapipelines.DeleteMediaPipelineKinesisVideoStreamPoolOutput), args.Error(1)
}

func Test_Mock_ChimeSDKMediaPipelineKinesisVideoStreamPool_List(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockChimeSDKMediaPipelineKinesisVideoStreamPoolClient)

	mockSvc.On("ListMediaPipelineKinesisVideoStreamPools", mock.Anything, mock.MatchedBy(func(
		in *chimesdkmediapipelines.ListMediaPipelineKinesisVideoStreamPoolsInput) bool {
		return in.NextToken == nil
	})).Return(&chimesdkmediapipelines.ListMediaPipelineKinesisVideoStreamPoolsOutput{
		KinesisVideoStreamPools: []mediapipelinestypes.KinesisVideoStreamPoolSummary{
			{PoolId: ptr.String("pool-1"), PoolName: ptr.String("meetings"),
				PoolArn: ptr.String("arn:aws:chime:us-east-1:123456789012:media-pipeline-kinesis-video-stream-pool/meetings")},
		},
		NextToken: ptr.String(mockNextPageToken),
	}, nil).Once()

	mockSvc.On("ListMediaPipelineKinesisVideoStreamPools", mock.Anything, mock.MatchedBy(func(
		in *chimesdkmediapipelines.ListMediaPipelineKinesisVideoStreamPoolsInput) bool {
		return in.NextToken != nil && *in.NextToken == mockNextPageToken
	})).Return(&chimesdkmediapipelines.ListMediaPipelineKinesisVideoStreamPoolsOutput{
		KinesisVideoStreamPools: []mediapipelinestypes.KinesisVideoStreamPoolSummary{
			{PoolId: ptr.String("pool-2"), PoolName: ptr.String("calls")},
		},
	}, nil).Once()

	lister := ChimeSDKMediaPipelineKinesisVideoStreamPoolLister{mockSvc: mockSvc}
	resources, err := lister.List(context.TODO(), testListerOpts)
	a.Nil(err)
	a.Len(resources, 2)
	a.Equal("meetings", resources[0].(*ChimeSDKMediaPipelineKinesisVideoStreamPool).String())
	a.Equal("calls", resources[1].(*ChimeSDKMediaPipelineKinesisVideoStreamPool).String())
	mockSvc.AssertExpectations(t)
}

func Test_Mock_ChimeSDKMediaPipelineKinesisVideoStreamPool_Remove(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockChimeSDKMediaPipelineKinesisVideoStreamPoolClient)

	mockSvc.On("DeleteMediaPipelineKinesisVideoStreamPool", mock.Anything,
		&chimesdkmediapipelines.DeleteMediaPipelineKinesisVideoStreamPoolInput{
			Identifier: ptr.String("pool-1"),
		}).Return(&chimesdkmediapipelines.DeleteMediaPipelineKinesisVideoStreamPoolOutput{}, nil)

	r := ChimeSDKMediaPipelineKinesisVideoStreamPool{svc: mockSvc, ID: ptr.String("pool-1")}
	a.Nil(r.Remove(context.TODO()))
	mockSvc.AssertExpectations(t)
}

func Test_ChimeSDKMediaPipelineKinesisVideoStreamPool_Properties(t *testing.T) {
	a := assert.New(t)

	r := ChimeSDKMediaPipelineKinesisVideoStreamPool{
		ID:   ptr.String("pool-1"),
		Name: ptr.String("meetings"),
	}

	props := r.Properties()
	a.Equal("pool-1", props.Get("ID"))
	a.Equal("meetings", props.Get("Name"))
	a.Equal("meetings", r.String())
}
