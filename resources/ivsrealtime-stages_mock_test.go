package resources

import (
	"context"
	"testing"

	"github.com/gotidy/ptr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"github.com/aws/aws-sdk-go-v2/service/ivsrealtime"
	ivsrealtimetypes "github.com/aws/aws-sdk-go-v2/service/ivsrealtime/types"
)

// mockIVSRealTimeClient implements the client interfaces of the Amazon IVS Real-Time Streaming resources.
type mockIVSRealTimeClient struct {
	mock.Mock
}

func (m *mockIVSRealTimeClient) ListStages(ctx context.Context, params *ivsrealtime.ListStagesInput,
	_ ...func(*ivsrealtime.Options)) (*ivsrealtime.ListStagesOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*ivsrealtime.ListStagesOutput), args.Error(1)
}

func (m *mockIVSRealTimeClient) DeleteStage(ctx context.Context, params *ivsrealtime.DeleteStageInput,
	_ ...func(*ivsrealtime.Options)) (*ivsrealtime.DeleteStageOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*ivsrealtime.DeleteStageOutput), args.Error(1)
}

func (m *mockIVSRealTimeClient) ListCompositions(ctx context.Context, params *ivsrealtime.ListCompositionsInput,
	_ ...func(*ivsrealtime.Options)) (*ivsrealtime.ListCompositionsOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*ivsrealtime.ListCompositionsOutput), args.Error(1)
}

func (m *mockIVSRealTimeClient) StopComposition(ctx context.Context, params *ivsrealtime.StopCompositionInput,
	_ ...func(*ivsrealtime.Options)) (*ivsrealtime.StopCompositionOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*ivsrealtime.StopCompositionOutput), args.Error(1)
}

func (m *mockIVSRealTimeClient) ListEncoderConfigurations(ctx context.Context, params *ivsrealtime.ListEncoderConfigurationsInput,
	_ ...func(*ivsrealtime.Options)) (*ivsrealtime.ListEncoderConfigurationsOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*ivsrealtime.ListEncoderConfigurationsOutput), args.Error(1)
}

func (m *mockIVSRealTimeClient) DeleteEncoderConfiguration(ctx context.Context, params *ivsrealtime.DeleteEncoderConfigurationInput,
	_ ...func(*ivsrealtime.Options)) (*ivsrealtime.DeleteEncoderConfigurationOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*ivsrealtime.DeleteEncoderConfigurationOutput), args.Error(1)
}

func (m *mockIVSRealTimeClient) ListStorageConfigurations(ctx context.Context, params *ivsrealtime.ListStorageConfigurationsInput,
	_ ...func(*ivsrealtime.Options)) (*ivsrealtime.ListStorageConfigurationsOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*ivsrealtime.ListStorageConfigurationsOutput), args.Error(1)
}

func (m *mockIVSRealTimeClient) DeleteStorageConfiguration(ctx context.Context, params *ivsrealtime.DeleteStorageConfigurationInput,
	_ ...func(*ivsrealtime.Options)) (*ivsrealtime.DeleteStorageConfigurationOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*ivsrealtime.DeleteStorageConfigurationOutput), args.Error(1)
}

func (m *mockIVSRealTimeClient) ListPublicKeys(ctx context.Context, params *ivsrealtime.ListPublicKeysInput,
	_ ...func(*ivsrealtime.Options)) (*ivsrealtime.ListPublicKeysOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*ivsrealtime.ListPublicKeysOutput), args.Error(1)
}

func (m *mockIVSRealTimeClient) DeletePublicKey(ctx context.Context, params *ivsrealtime.DeletePublicKeyInput,
	_ ...func(*ivsrealtime.Options)) (*ivsrealtime.DeletePublicKeyOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*ivsrealtime.DeletePublicKeyOutput), args.Error(1)
}

func (m *mockIVSRealTimeClient) ListIngestConfigurations(ctx context.Context, params *ivsrealtime.ListIngestConfigurationsInput,
	_ ...func(*ivsrealtime.Options)) (*ivsrealtime.ListIngestConfigurationsOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*ivsrealtime.ListIngestConfigurationsOutput), args.Error(1)
}

func (m *mockIVSRealTimeClient) DeleteIngestConfiguration(ctx context.Context, params *ivsrealtime.DeleteIngestConfigurationInput,
	_ ...func(*ivsrealtime.Options)) (*ivsrealtime.DeleteIngestConfigurationOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*ivsrealtime.DeleteIngestConfigurationOutput), args.Error(1)
}

func Test_Mock_IVSRealTimeStage_List(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockIVSRealTimeClient)

	mockSvc.On("ListStages", mock.Anything, mock.MatchedBy(func(in *ivsrealtime.ListStagesInput) bool {
		return in.NextToken == nil
	})).Return(&ivsrealtime.ListStagesOutput{
		Stages: []ivsrealtimetypes.StageSummary{{
			Arn:             ptr.String("arn-1"),
			Name:            ptr.String("first"),
			Tags:            map[string]string{"Environment": "test"},
			ActiveSessionId: ptr.String("session-1"),
		}},
		NextToken: ptr.String(mockNextPageToken),
	}, nil).Once()
	mockSvc.On("ListStages", mock.Anything, mock.MatchedBy(func(in *ivsrealtime.ListStagesInput) bool {
		return in.NextToken != nil && *in.NextToken == mockNextPageToken
	})).Return(&ivsrealtime.ListStagesOutput{
		Stages: []ivsrealtimetypes.StageSummary{{
			Arn: ptr.String("arn-2"),
		}},
	}, nil).Once()

	lister := IVSRealTimeStageLister{mockSvc: mockSvc}
	resources, err := lister.List(context.TODO(), testListerOpts)
	a.Nil(err)
	a.Len(resources, 2)

	first := resources[0].(*IVSRealTimeStage)
	second := resources[1].(*IVSRealTimeStage)
	a.Equal("first", first.String())
	a.Equal("test", first.Tags["Environment"])
	a.Equal("arn-2", second.String())
	mockSvc.AssertExpectations(t)
}

func Test_Mock_IVSRealTimeStage_Remove(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockIVSRealTimeClient)

	mockSvc.On("DeleteStage", mock.Anything, &ivsrealtime.DeleteStageInput{
		Arn: ptr.String("arn-1"),
	}).Return(&ivsrealtime.DeleteStageOutput{}, nil).Once()

	r := IVSRealTimeStage{svc: mockSvc, ARN: ptr.String("arn-1")}
	a.Nil(r.Remove(context.TODO()))
	mockSvc.AssertExpectations(t)
}

func Test_IVSRealTimeStage_Properties(t *testing.T) {
	a := assert.New(t)

	r := IVSRealTimeStage{
		ARN:             ptr.String("arn-1"),
		Name:            ptr.String("first"),
		Tags:            map[string]string{"Environment": "test"},
		ActiveSessionID: ptr.String("session-1"),
	}

	props := r.Properties()
	a.Equal("arn-1", props.Get("ARN"))
	a.Equal("first", props.Get("Name"))
	a.Equal("test", props.Get("tag:Environment"))
	a.Equal("session-1", props.Get("ActiveSessionID"))
	a.Equal("first", r.String())
}
