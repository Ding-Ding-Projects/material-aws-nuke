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

type mockChimeSDKVoiceSIPRuleClient struct {
	mock.Mock
}

//nolint:staticcheck // the method name is defined by the AWS SDK client interface
func (m *mockChimeSDKVoiceSIPRuleClient) ListSipRules(ctx context.Context, params *chimesdkvoice.ListSipRulesInput,
	_ ...func(*chimesdkvoice.Options)) (*chimesdkvoice.ListSipRulesOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*chimesdkvoice.ListSipRulesOutput), args.Error(1)
}

//nolint:staticcheck // the method name is defined by the AWS SDK client interface
func (m *mockChimeSDKVoiceSIPRuleClient) UpdateSipRule(ctx context.Context, params *chimesdkvoice.UpdateSipRuleInput,
	_ ...func(*chimesdkvoice.Options)) (*chimesdkvoice.UpdateSipRuleOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*chimesdkvoice.UpdateSipRuleOutput), args.Error(1)
}

//nolint:staticcheck // the method name is defined by the AWS SDK client interface
func (m *mockChimeSDKVoiceSIPRuleClient) DeleteSipRule(ctx context.Context, params *chimesdkvoice.DeleteSipRuleInput,
	_ ...func(*chimesdkvoice.Options)) (*chimesdkvoice.DeleteSipRuleOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*chimesdkvoice.DeleteSipRuleOutput), args.Error(1)
}

func Test_Mock_ChimeSDKVoiceSIPRule_List(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockChimeSDKVoiceSIPRuleClient)

	mockSvc.On("ListSipRules", mock.Anything, mock.MatchedBy(func(in *chimesdkvoice.ListSipRulesInput) bool {
		return in.NextToken == nil
	})).Return(&chimesdkvoice.ListSipRulesOutput{
		SipRules: []chimesdkvoicetypes.SipRule{
			{SipRuleId: ptr.String("rule-1"), Name: ptr.String("inbound"), Disabled: ptr.Bool(false),
				TriggerType: chimesdkvoicetypes.SipRuleTriggerTypeToPhoneNumber, TriggerValue: ptr.String("+15555550100")},
		},
		NextToken: ptr.String(mockNextPageToken),
	}, nil).Once()

	mockSvc.On("ListSipRules", mock.Anything, mock.MatchedBy(func(in *chimesdkvoice.ListSipRulesInput) bool {
		return in.NextToken != nil && *in.NextToken == mockNextPageToken
	})).Return(&chimesdkvoice.ListSipRulesOutput{
		SipRules: []chimesdkvoicetypes.SipRule{
			{SipRuleId: ptr.String("rule-2"), Name: ptr.String("by-host"), Disabled: ptr.Bool(true)},
		},
	}, nil).Once()

	lister := ChimeSDKVoiceSIPRuleLister{mockSvc: mockSvc}
	resources, err := lister.List(context.TODO(), testListerOpts)
	a.Nil(err)
	a.Len(resources, 2)

	first := resources[0].(*ChimeSDKVoiceSIPRule)
	a.Equal("inbound", first.String())
	a.Equal("ToPhoneNumber", first.TriggerType)
	a.Equal("by-host", resources[1].(*ChimeSDKVoiceSIPRule).String())
	mockSvc.AssertExpectations(t)
}

func Test_Mock_ChimeSDKVoiceSIPRule_Remove_Enabled(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockChimeSDKVoiceSIPRuleClient)

	mockSvc.On("UpdateSipRule", mock.Anything, &chimesdkvoice.UpdateSipRuleInput{
		SipRuleId: ptr.String("rule-1"),
		Name:      ptr.String("inbound"),
		Disabled:  ptr.Bool(true),
	}).Return(&chimesdkvoice.UpdateSipRuleOutput{}, nil).Once()

	mockSvc.On("DeleteSipRule", mock.Anything, &chimesdkvoice.DeleteSipRuleInput{
		SipRuleId: ptr.String("rule-1"),
	}).Return(&chimesdkvoice.DeleteSipRuleOutput{}, nil).Once()

	r := ChimeSDKVoiceSIPRule{svc: mockSvc, ID: ptr.String("rule-1"), Name: ptr.String("inbound"), Disabled: ptr.Bool(false)}
	a.Nil(r.Remove(context.TODO()))
	mockSvc.AssertExpectations(t)
}

func Test_Mock_ChimeSDKVoiceSIPRule_Remove_Disabled(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockChimeSDKVoiceSIPRuleClient)

	mockSvc.On("DeleteSipRule", mock.Anything, &chimesdkvoice.DeleteSipRuleInput{
		SipRuleId: ptr.String("rule-2"),
	}).Return(&chimesdkvoice.DeleteSipRuleOutput{}, nil).Once()

	r := ChimeSDKVoiceSIPRule{svc: mockSvc, ID: ptr.String("rule-2"), Name: ptr.String("by-host"), Disabled: ptr.Bool(true)}
	a.Nil(r.Remove(context.TODO()))
	mockSvc.AssertNotCalled(t, "UpdateSipRule", mock.Anything, mock.Anything)
	mockSvc.AssertExpectations(t)
}

func Test_ChimeSDKVoiceSIPRule_Properties(t *testing.T) {
	a := assert.New(t)

	r := ChimeSDKVoiceSIPRule{
		ID:           ptr.String("rule-1"),
		Name:         ptr.String("inbound"),
		TriggerType:  "ToPhoneNumber",
		TriggerValue: ptr.String("+15555550100"),
		Disabled:     ptr.Bool(false),
	}

	props := r.Properties()
	a.Equal("rule-1", props.Get("ID"))
	a.Equal("inbound", props.Get("Name"))
	a.Equal("ToPhoneNumber", props.Get("TriggerType"))
	a.Equal("+15555550100", props.Get("TriggerValue"))
	a.Equal("false", props.Get("Disabled"))
	a.Equal("inbound", r.String())
}
