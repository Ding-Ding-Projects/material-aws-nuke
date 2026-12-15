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

type mockChimeSDKVoiceSIPMediaApplicationClient struct {
	mock.Mock
}

//nolint:staticcheck // the method name is defined by the AWS SDK client interface
func (m *mockChimeSDKVoiceSIPMediaApplicationClient) ListSipMediaApplications(ctx context.Context,
	params *chimesdkvoice.ListSipMediaApplicationsInput,
	_ ...func(*chimesdkvoice.Options)) (*chimesdkvoice.ListSipMediaApplicationsOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*chimesdkvoice.ListSipMediaApplicationsOutput), args.Error(1)
}

//nolint:staticcheck // the method name is defined by the AWS SDK client interface
func (m *mockChimeSDKVoiceSIPMediaApplicationClient) DeleteSipMediaApplication(ctx context.Context,
	params *chimesdkvoice.DeleteSipMediaApplicationInput,
	_ ...func(*chimesdkvoice.Options)) (*chimesdkvoice.DeleteSipMediaApplicationOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*chimesdkvoice.DeleteSipMediaApplicationOutput), args.Error(1)
}

func Test_Mock_ChimeSDKVoiceSIPMediaApplication_List(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockChimeSDKVoiceSIPMediaApplicationClient)

	mockSvc.On("ListSipMediaApplications", mock.Anything, mock.MatchedBy(func(in *chimesdkvoice.ListSipMediaApplicationsInput) bool {
		return in.NextToken == nil
	})).Return(&chimesdkvoice.ListSipMediaApplicationsOutput{
		SipMediaApplications: []chimesdkvoicetypes.SipMediaApplication{
			{SipMediaApplicationId: ptr.String("sma-1"), Name: ptr.String("ivr"),
				AwsRegion: ptr.String(string(chimesdkvoicetypes.VoiceConnectorAwsRegionUsWest2))},
		},
		NextToken: ptr.String(mockNextPageToken),
	}, nil).Once()

	mockSvc.On("ListSipMediaApplications", mock.Anything, mock.MatchedBy(func(in *chimesdkvoice.ListSipMediaApplicationsInput) bool {
		return in.NextToken != nil && *in.NextToken == mockNextPageToken
	})).Return(&chimesdkvoice.ListSipMediaApplicationsOutput{
		SipMediaApplications: []chimesdkvoicetypes.SipMediaApplication{
			{SipMediaApplicationId: ptr.String("sma-2"), Name: ptr.String("voicemail")},
		},
	}, nil).Once()

	lister := ChimeSDKVoiceSIPMediaApplicationLister{mockSvc: mockSvc}
	resources, err := lister.List(context.TODO(), testListerOpts)
	a.Nil(err)
	a.Len(resources, 2)
	a.Equal("ivr", resources[0].(*ChimeSDKVoiceSIPMediaApplication).String())
	a.Equal(string(chimesdkvoicetypes.VoiceConnectorAwsRegionUsWest2), *resources[0].(*ChimeSDKVoiceSIPMediaApplication).AwsRegion)
	a.Equal("voicemail", resources[1].(*ChimeSDKVoiceSIPMediaApplication).String())
	mockSvc.AssertExpectations(t)
}

func Test_Mock_ChimeSDKVoiceSIPMediaApplication_Remove(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockChimeSDKVoiceSIPMediaApplicationClient)

	mockSvc.On("DeleteSipMediaApplication", mock.Anything, &chimesdkvoice.DeleteSipMediaApplicationInput{
		SipMediaApplicationId: ptr.String("sma-1"),
	}).Return(&chimesdkvoice.DeleteSipMediaApplicationOutput{}, nil)

	r := ChimeSDKVoiceSIPMediaApplication{svc: mockSvc, ID: ptr.String("sma-1"), Name: ptr.String("ivr")}
	a.Nil(r.Remove(context.TODO()))
	mockSvc.AssertExpectations(t)
}

func Test_ChimeSDKVoiceSIPMediaApplication_Properties(t *testing.T) {
	a := assert.New(t)

	r := ChimeSDKVoiceSIPMediaApplication{
		ID:        ptr.String("sma-1"),
		ARN:       ptr.String("arn:aws:chime:us-east-1:123456789012:sma/sma-1"),
		Name:      ptr.String("ivr"),
		AwsRegion: ptr.String(string(chimesdkvoicetypes.VoiceConnectorAwsRegionUsWest2)),
	}

	props := r.Properties()
	a.Equal("sma-1", props.Get("ID"))
	a.Equal("arn:aws:chime:us-east-1:123456789012:sma/sma-1", props.Get("ARN"))
	a.Equal("ivr", props.Get("Name"))
	a.Equal(string(chimesdkvoicetypes.VoiceConnectorAwsRegionUsWest2), props.Get("AwsRegion"))
	a.Equal("ivr", r.String())
}
