package resources

import (
	"context"
	"testing"

	"github.com/gotidy/ptr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"github.com/aws/aws-sdk-go-v2/service/chimesdkvoice"
	chimesdkvoicetypes "github.com/aws/aws-sdk-go-v2/service/chimesdkvoice/types"
)

type mockChimeSDKVoiceConnectorClient struct {
	mock.Mock
}

func (m *mockChimeSDKVoiceConnectorClient) ListVoiceConnectors(ctx context.Context, params *chimesdkvoice.ListVoiceConnectorsInput,
	_ ...func(*chimesdkvoice.Options)) (*chimesdkvoice.ListVoiceConnectorsOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*chimesdkvoice.ListVoiceConnectorsOutput), args.Error(1)
}

func (m *mockChimeSDKVoiceConnectorClient) DeleteVoiceConnector(ctx context.Context, params *chimesdkvoice.DeleteVoiceConnectorInput,
	_ ...func(*chimesdkvoice.Options)) (*chimesdkvoice.DeleteVoiceConnectorOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*chimesdkvoice.DeleteVoiceConnectorOutput), args.Error(1)
}

func Test_Mock_ChimeSDKVoiceConnector_List(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockChimeSDKVoiceConnectorClient)

	mockSvc.On("ListVoiceConnectors", mock.Anything, mock.MatchedBy(func(in *chimesdkvoice.ListVoiceConnectorsInput) bool {
		return in.NextToken == nil
	})).Return(&chimesdkvoice.ListVoiceConnectorsOutput{
		VoiceConnectors: []chimesdkvoicetypes.VoiceConnector{
			{VoiceConnectorId: ptr.String("vc-1"), Name: ptr.String("pbx-trunk"),
				AwsRegion: chimesdkvoicetypes.VoiceConnectorAwsRegionUsEast1, RequireEncryption: ptr.Bool(true),
				OutboundHostName: ptr.String("vc-1.voiceconnector.chime.aws")},
		},
		NextToken: ptr.String(mockNextPageToken),
	}, nil).Once()

	mockSvc.On("ListVoiceConnectors", mock.Anything, mock.MatchedBy(func(in *chimesdkvoice.ListVoiceConnectorsInput) bool {
		return in.NextToken != nil && *in.NextToken == mockNextPageToken
	})).Return(&chimesdkvoice.ListVoiceConnectorsOutput{
		VoiceConnectors: []chimesdkvoicetypes.VoiceConnector{
			{VoiceConnectorId: ptr.String("vc-2"), Name: ptr.String("backup-trunk")},
		},
	}, nil).Once()

	lister := ChimeSDKVoiceConnectorLister{mockSvc: mockSvc}
	resources, err := lister.List(context.TODO(), testListerOpts)
	a.Nil(err)
	a.Len(resources, 2)

	first := resources[0].(*ChimeSDKVoiceConnector)
	a.Equal("pbx-trunk", first.String())
	a.Equal(string(chimesdkvoicetypes.VoiceConnectorAwsRegionUsEast1), first.AwsRegion)
	a.True(*first.RequireEncryption)
	a.Equal("backup-trunk", resources[1].(*ChimeSDKVoiceConnector).String())
	mockSvc.AssertExpectations(t)
}

func Test_Mock_ChimeSDKVoiceConnector_Remove(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockChimeSDKVoiceConnectorClient)

	mockSvc.On("DeleteVoiceConnector", mock.Anything, &chimesdkvoice.DeleteVoiceConnectorInput{
		VoiceConnectorId: ptr.String("vc-1"),
	}).Return(&chimesdkvoice.DeleteVoiceConnectorOutput{}, nil)

	r := ChimeSDKVoiceConnector{svc: mockSvc, ID: ptr.String("vc-1"), Name: ptr.String("pbx-trunk")}
	a.Nil(r.Remove(context.TODO()))
	mockSvc.AssertExpectations(t)
}

func Test_ChimeSDKVoiceConnector_Properties(t *testing.T) {
	a := assert.New(t)

	r := ChimeSDKVoiceConnector{
		ID:                ptr.String("vc-1"),
		Name:              ptr.String("pbx-trunk"),
		AwsRegion:         string(chimesdkvoicetypes.VoiceConnectorAwsRegionUsEast1),
		OutboundHostName:  ptr.String("vc-1.voiceconnector.chime.aws"),
		RequireEncryption: ptr.Bool(true),
	}

	props := r.Properties()
	a.Equal("vc-1", props.Get("ID"))
	a.Equal("pbx-trunk", props.Get("Name"))
	a.Equal(string(chimesdkvoicetypes.VoiceConnectorAwsRegionUsEast1), props.Get("AwsRegion"))
	a.Equal("vc-1.voiceconnector.chime.aws", props.Get("OutboundHostName"))
	a.Equal("true", props.Get("RequireEncryption"))
	a.Equal("pbx-trunk", r.String())
}
