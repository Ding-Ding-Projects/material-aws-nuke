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

type mockChimeSDKMediaInsightsPipelineConfigurationClient struct {
	mock.Mock
}

func (m *mockChimeSDKMediaInsightsPipelineConfigurationClient) ListMediaInsightsPipelineConfigurations(ctx context.Context,
	params *chimesdkmediapipelines.ListMediaInsightsPipelineConfigurationsInput,
	_ ...func(*chimesdkmediapipelines.Options)) (*chimesdkmediapipelines.ListMediaInsightsPipelineConfigurationsOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*chimesdkmediapipelines.ListMediaInsightsPipelineConfigurationsOutput), args.Error(1)
}

func (m *mockChimeSDKMediaInsightsPipelineConfigurationClient) DeleteMediaInsightsPipelineConfiguration(ctx context.Context,
	params *chimesdkmediapipelines.DeleteMediaInsightsPipelineConfigurationInput,
	_ ...func(*chimesdkmediapipelines.Options)) (*chimesdkmediapipelines.DeleteMediaInsightsPipelineConfigurationOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*chimesdkmediapipelines.DeleteMediaInsightsPipelineConfigurationOutput), args.Error(1)
}

func Test_Mock_ChimeSDKMediaInsightsPipelineConfiguration_List(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockChimeSDKMediaInsightsPipelineConfigurationClient)

	mockSvc.On("ListMediaInsightsPipelineConfigurations", mock.Anything, mock.MatchedBy(func(
		in *chimesdkmediapipelines.ListMediaInsightsPipelineConfigurationsInput) bool {
		return in.NextToken == nil
	})).Return(&chimesdkmediapipelines.ListMediaInsightsPipelineConfigurationsOutput{
		MediaInsightsPipelineConfigurations: []mediapipelinestypes.MediaInsightsPipelineConfigurationSummary{
			{MediaInsightsPipelineConfigurationId: ptr.String("cfg-1"), MediaInsightsPipelineConfigurationName: ptr.String("call-analytics")},
		},
		NextToken: ptr.String(mockNextPageToken),
	}, nil).Once()

	mockSvc.On("ListMediaInsightsPipelineConfigurations", mock.Anything, mock.MatchedBy(func(
		in *chimesdkmediapipelines.ListMediaInsightsPipelineConfigurationsInput) bool {
		return in.NextToken != nil && *in.NextToken == mockNextPageToken
	})).Return(&chimesdkmediapipelines.ListMediaInsightsPipelineConfigurationsOutput{
		MediaInsightsPipelineConfigurations: []mediapipelinestypes.MediaInsightsPipelineConfigurationSummary{
			{MediaInsightsPipelineConfigurationId: ptr.String("cfg-2"), MediaInsightsPipelineConfigurationName: ptr.String("voice-tone")},
		},
	}, nil).Once()

	lister := ChimeSDKMediaInsightsPipelineConfigurationLister{mockSvc: mockSvc}
	resources, err := lister.List(context.TODO(), testListerOpts)
	a.Nil(err)
	a.Len(resources, 2)
	a.Equal("call-analytics", resources[0].(*ChimeSDKMediaInsightsPipelineConfiguration).String())
	a.Equal("voice-tone", resources[1].(*ChimeSDKMediaInsightsPipelineConfiguration).String())
	mockSvc.AssertExpectations(t)
}

func Test_Mock_ChimeSDKMediaInsightsPipelineConfiguration_Remove(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockChimeSDKMediaInsightsPipelineConfigurationClient)

	mockSvc.On("DeleteMediaInsightsPipelineConfiguration", mock.Anything,
		&chimesdkmediapipelines.DeleteMediaInsightsPipelineConfigurationInput{
			Identifier: ptr.String("cfg-1"),
		}).Return(&chimesdkmediapipelines.DeleteMediaInsightsPipelineConfigurationOutput{}, nil)

	r := ChimeSDKMediaInsightsPipelineConfiguration{svc: mockSvc, ID: ptr.String("cfg-1")}
	a.Nil(r.Remove(context.TODO()))
	mockSvc.AssertExpectations(t)
}

func Test_ChimeSDKMediaInsightsPipelineConfiguration_Properties(t *testing.T) {
	a := assert.New(t)

	r := ChimeSDKMediaInsightsPipelineConfiguration{
		ID:   ptr.String("cfg-1"),
		Name: ptr.String("call-analytics"),
	}

	props := r.Properties()
	a.Equal("cfg-1", props.Get("ID"))
	a.Equal("call-analytics", props.Get("Name"))
	a.Equal("call-analytics", r.String())
}
