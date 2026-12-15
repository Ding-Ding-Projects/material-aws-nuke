package resources

import (
	"context"
	"testing"

	"github.com/gotidy/ptr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"github.com/aws/aws-sdk-go-v2/service/ivs"
	ivstypes "github.com/aws/aws-sdk-go-v2/service/ivs/types"
)

// mockIVSClient implements the client interfaces of the Amazon IVS resources.
type mockIVSClient struct {
	mock.Mock
}

func (m *mockIVSClient) ListChannels(ctx context.Context, params *ivs.ListChannelsInput,
	_ ...func(*ivs.Options)) (*ivs.ListChannelsOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*ivs.ListChannelsOutput), args.Error(1)
}

func (m *mockIVSClient) DeleteChannel(ctx context.Context, params *ivs.DeleteChannelInput,
	_ ...func(*ivs.Options)) (*ivs.DeleteChannelOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*ivs.DeleteChannelOutput), args.Error(1)
}

func (m *mockIVSClient) StopStream(ctx context.Context, params *ivs.StopStreamInput,
	_ ...func(*ivs.Options)) (*ivs.StopStreamOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*ivs.StopStreamOutput), args.Error(1)
}

func (m *mockIVSClient) ListStreamKeys(ctx context.Context, params *ivs.ListStreamKeysInput,
	_ ...func(*ivs.Options)) (*ivs.ListStreamKeysOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*ivs.ListStreamKeysOutput), args.Error(1)
}

func (m *mockIVSClient) DeleteStreamKey(ctx context.Context, params *ivs.DeleteStreamKeyInput,
	_ ...func(*ivs.Options)) (*ivs.DeleteStreamKeyOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*ivs.DeleteStreamKeyOutput), args.Error(1)
}

func (m *mockIVSClient) ListPlaybackKeyPairs(ctx context.Context, params *ivs.ListPlaybackKeyPairsInput,
	_ ...func(*ivs.Options)) (*ivs.ListPlaybackKeyPairsOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*ivs.ListPlaybackKeyPairsOutput), args.Error(1)
}

func (m *mockIVSClient) DeletePlaybackKeyPair(ctx context.Context, params *ivs.DeletePlaybackKeyPairInput,
	_ ...func(*ivs.Options)) (*ivs.DeletePlaybackKeyPairOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*ivs.DeletePlaybackKeyPairOutput), args.Error(1)
}

func (m *mockIVSClient) ListRecordingConfigurations(ctx context.Context, params *ivs.ListRecordingConfigurationsInput,
	_ ...func(*ivs.Options)) (*ivs.ListRecordingConfigurationsOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*ivs.ListRecordingConfigurationsOutput), args.Error(1)
}

func (m *mockIVSClient) DeleteRecordingConfiguration(ctx context.Context, params *ivs.DeleteRecordingConfigurationInput,
	_ ...func(*ivs.Options)) (*ivs.DeleteRecordingConfigurationOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*ivs.DeleteRecordingConfigurationOutput), args.Error(1)
}

func (m *mockIVSClient) ListPlaybackRestrictionPolicies(ctx context.Context, params *ivs.ListPlaybackRestrictionPoliciesInput,
	_ ...func(*ivs.Options)) (*ivs.ListPlaybackRestrictionPoliciesOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*ivs.ListPlaybackRestrictionPoliciesOutput), args.Error(1)
}

func (m *mockIVSClient) DeletePlaybackRestrictionPolicy(ctx context.Context, params *ivs.DeletePlaybackRestrictionPolicyInput,
	_ ...func(*ivs.Options)) (*ivs.DeletePlaybackRestrictionPolicyOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*ivs.DeletePlaybackRestrictionPolicyOutput), args.Error(1)
}

func (m *mockIVSClient) ListAdConfigurations(ctx context.Context, params *ivs.ListAdConfigurationsInput,
	_ ...func(*ivs.Options)) (*ivs.ListAdConfigurationsOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*ivs.ListAdConfigurationsOutput), args.Error(1)
}

func (m *mockIVSClient) DeleteAdConfiguration(ctx context.Context, params *ivs.DeleteAdConfigurationInput,
	_ ...func(*ivs.Options)) (*ivs.DeleteAdConfigurationOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*ivs.DeleteAdConfigurationOutput), args.Error(1)
}

func (m *mockIVSClient) ListFailoverSlateConfigurations(ctx context.Context, params *ivs.ListFailoverSlateConfigurationsInput,
	_ ...func(*ivs.Options)) (*ivs.ListFailoverSlateConfigurationsOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*ivs.ListFailoverSlateConfigurationsOutput), args.Error(1)
}

func (m *mockIVSClient) DeleteFailoverSlateConfiguration(ctx context.Context, params *ivs.DeleteFailoverSlateConfigurationInput,
	_ ...func(*ivs.Options)) (*ivs.DeleteFailoverSlateConfigurationOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*ivs.DeleteFailoverSlateConfigurationOutput), args.Error(1)
}

func Test_Mock_IVSChannel_List(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockIVSClient)

	mockSvc.On("ListChannels", mock.Anything, mock.MatchedBy(func(in *ivs.ListChannelsInput) bool {
		return in.NextToken == nil
	})).Return(&ivs.ListChannelsOutput{
		Channels: []ivstypes.ChannelSummary{{
			Arn:         ptr.String("arn-1"),
			Name:        ptr.String("first"),
			Type:        ivstypes.ChannelTypeStandardChannelType,
			LatencyMode: ivstypes.ChannelLatencyModeLowLatency,
			Tags:        map[string]string{"Environment": "test"},
		}},
		NextToken: ptr.String(mockNextPageToken),
	}, nil).Once()
	mockSvc.On("ListChannels", mock.Anything, mock.MatchedBy(func(in *ivs.ListChannelsInput) bool {
		return in.NextToken != nil && *in.NextToken == mockNextPageToken
	})).Return(&ivs.ListChannelsOutput{
		Channels: []ivstypes.ChannelSummary{{
			Arn: ptr.String("arn-2"),
		}},
	}, nil).Once()

	lister := IVSChannelLister{mockSvc: mockSvc}
	resources, err := lister.List(context.TODO(), testListerOpts)
	a.Nil(err)
	a.Len(resources, 2)

	first := resources[0].(*IVSChannel)
	second := resources[1].(*IVSChannel)
	a.Equal("first", first.String())
	a.Equal("STANDARD", first.Type)
	a.Equal("test", first.Tags["Environment"])
	a.Equal("arn-2", second.String())
	mockSvc.AssertExpectations(t)
}

func Test_Mock_IVSChannel_Remove(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockIVSClient)

	mockSvc.On("StopStream", mock.Anything, &ivs.StopStreamInput{
		ChannelArn: ptr.String("arn-1"),
	}).Return(&ivs.StopStreamOutput{}, &ivstypes.ChannelNotBroadcasting{}).Once()
	mockSvc.On("DeleteChannel", mock.Anything, &ivs.DeleteChannelInput{
		Arn: ptr.String("arn-1"),
	}).Return(&ivs.DeleteChannelOutput{}, nil).Once()

	r := IVSChannel{svc: mockSvc, ARN: ptr.String("arn-1")}
	a.Nil(r.Remove(context.TODO()))
	mockSvc.AssertExpectations(t)
}

func Test_IVSChannel_Properties(t *testing.T) {
	a := assert.New(t)

	r := IVSChannel{
		ARN:                       ptr.String("arn-1"),
		Name:                      ptr.String("first"),
		Type:                      "STANDARD",
		LatencyMode:               "LOW",
		RecordingConfigurationARN: ptr.String("rec-1"),
	}

	props := r.Properties()
	a.Equal("arn-1", props.Get("ARN"))
	a.Equal("STANDARD", props.Get("Type"))
	a.Equal("LOW", props.Get("LatencyMode"))
	a.Equal("rec-1", props.Get("RecordingConfigurationARN"))
	a.Equal("first", r.String())
}

func Test_Mock_IVSChannel_Remove_Live(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockIVSClient)

	mockSvc.On("StopStream", mock.Anything, &ivs.StopStreamInput{
		ChannelArn: ptr.String("arn-1"),
	}).Return(&ivs.StopStreamOutput{}, nil).Once()
	mockSvc.On("DeleteChannel", mock.Anything, &ivs.DeleteChannelInput{
		Arn: ptr.String("arn-1"),
	}).Return(&ivs.DeleteChannelOutput{}, nil).Once()

	r := IVSChannel{svc: mockSvc, ARN: ptr.String("arn-1")}
	a.Nil(r.Remove(context.TODO()))
	mockSvc.AssertExpectations(t)
}

func Test_Mock_IVSChannel_Remove_StopStreamError(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockIVSClient)

	mockSvc.On("StopStream", mock.Anything, mock.Anything).
		Return(&ivs.StopStreamOutput{}, &ivstypes.AccessDeniedException{Message: ptr.String("denied")}).Once()

	r := IVSChannel{svc: mockSvc, ARN: ptr.String("arn-1")}
	a.NotNil(r.Remove(context.TODO()))
	mockSvc.AssertNotCalled(t, "DeleteChannel", mock.Anything, mock.Anything)
	mockSvc.AssertExpectations(t)
}
