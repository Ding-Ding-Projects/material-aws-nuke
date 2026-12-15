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

type mockChimeSDKVoiceProfileDomainClient struct {
	mock.Mock
}

func (m *mockChimeSDKVoiceProfileDomainClient) ListVoiceProfileDomains(ctx context.Context,
	params *chimesdkvoice.ListVoiceProfileDomainsInput,
	_ ...func(*chimesdkvoice.Options)) (*chimesdkvoice.ListVoiceProfileDomainsOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*chimesdkvoice.ListVoiceProfileDomainsOutput), args.Error(1)
}

func (m *mockChimeSDKVoiceProfileDomainClient) DeleteVoiceProfileDomain(ctx context.Context,
	params *chimesdkvoice.DeleteVoiceProfileDomainInput,
	_ ...func(*chimesdkvoice.Options)) (*chimesdkvoice.DeleteVoiceProfileDomainOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*chimesdkvoice.DeleteVoiceProfileDomainOutput), args.Error(1)
}

func Test_Mock_ChimeSDKVoiceProfileDomain_List(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockChimeSDKVoiceProfileDomainClient)

	mockSvc.On("ListVoiceProfileDomains", mock.Anything, mock.MatchedBy(func(in *chimesdkvoice.ListVoiceProfileDomainsInput) bool {
		return in.NextToken == nil
	})).Return(&chimesdkvoice.ListVoiceProfileDomainsOutput{
		VoiceProfileDomains: []chimesdkvoicetypes.VoiceProfileDomainSummary{
			{VoiceProfileDomainId: ptr.String("vpd-1"), Name: ptr.String("support-agents")},
		},
		NextToken: ptr.String(mockNextPageToken),
	}, nil).Once()

	mockSvc.On("ListVoiceProfileDomains", mock.Anything, mock.MatchedBy(func(in *chimesdkvoice.ListVoiceProfileDomainsInput) bool {
		return in.NextToken != nil && *in.NextToken == mockNextPageToken
	})).Return(&chimesdkvoice.ListVoiceProfileDomainsOutput{
		VoiceProfileDomains: []chimesdkvoicetypes.VoiceProfileDomainSummary{
			{VoiceProfileDomainId: ptr.String("vpd-2"), Name: ptr.String("callers")},
		},
	}, nil).Once()

	lister := ChimeSDKVoiceProfileDomainLister{mockSvc: mockSvc}
	resources, err := lister.List(context.TODO(), testListerOpts)
	a.Nil(err)
	a.Len(resources, 2)
	a.Equal("support-agents", resources[0].(*ChimeSDKVoiceProfileDomain).String())
	a.Equal("callers", resources[1].(*ChimeSDKVoiceProfileDomain).String())
	mockSvc.AssertExpectations(t)
}

func Test_Mock_ChimeSDKVoiceProfileDomain_Remove(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockChimeSDKVoiceProfileDomainClient)

	mockSvc.On("DeleteVoiceProfileDomain", mock.Anything, &chimesdkvoice.DeleteVoiceProfileDomainInput{
		VoiceProfileDomainId: ptr.String("vpd-1"),
	}).Return(&chimesdkvoice.DeleteVoiceProfileDomainOutput{}, nil)

	r := ChimeSDKVoiceProfileDomain{svc: mockSvc, ID: ptr.String("vpd-1"), Name: ptr.String("support-agents")}
	a.Nil(r.Remove(context.TODO()))
	mockSvc.AssertExpectations(t)
}

func Test_ChimeSDKVoiceProfileDomain_Properties(t *testing.T) {
	a := assert.New(t)

	r := ChimeSDKVoiceProfileDomain{
		ID:          ptr.String("vpd-1"),
		Name:        ptr.String("support-agents"),
		Description: ptr.String("speaker search for agents"),
	}

	props := r.Properties()
	a.Equal("vpd-1", props.Get("ID"))
	a.Equal("support-agents", props.Get("Name"))
	a.Equal("speaker search for agents", props.Get("Description"))
	a.Equal("support-agents", r.String())
}
