package resources

import (
	"context"
	"testing"

	"github.com/gotidy/ptr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"github.com/aws/aws-sdk-go-v2/service/route53recoverycontrolconfig"
	arcconfigtypes "github.com/aws/aws-sdk-go-v2/service/route53recoverycontrolconfig/types"
)

func Test_Mock_Route53RecoveryControlConfigSafetyRule_List(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockRoute53RecoveryControlConfigClient)

	mockSvc.On("ListControlPanels", mock.Anything, mock.Anything).
		Return(&route53recoverycontrolconfig.ListControlPanelsOutput{
			ControlPanels: []arcconfigtypes.ControlPanel{{ControlPanelArn: ptr.String("arn:panel/custom")}},
		}, nil).Once()
	mockSvc.On("ListSafetyRules", mock.Anything,
		mock.MatchedBy(func(in *route53recoverycontrolconfig.ListSafetyRulesInput) bool {
			return *in.ControlPanelArn == "arn:panel/custom" && in.NextToken == nil
		})).
		Return(&route53recoverycontrolconfig.ListSafetyRulesOutput{
			SafetyRules: []arcconfigtypes.Rule{
				{ASSERTION: &arcconfigtypes.AssertionRule{SafetyRuleArn: ptr.String("arn:rule/assert"),
					Name: ptr.String("assert"), ControlPanelArn: ptr.String("arn:panel/custom"),
					Status: arcconfigtypes.StatusDeployed}},
			},
			NextToken: ptr.String(mockNextPageToken),
		}, nil).Once()
	mockSvc.On("ListSafetyRules", mock.Anything,
		mock.MatchedBy(func(in *route53recoverycontrolconfig.ListSafetyRulesInput) bool {
			return in.NextToken != nil && *in.NextToken == mockNextPageToken
		})).
		Return(&route53recoverycontrolconfig.ListSafetyRulesOutput{
			SafetyRules: []arcconfigtypes.Rule{
				{GATING: &arcconfigtypes.GatingRule{SafetyRuleArn: ptr.String("arn:rule/gate"),
					Name: ptr.String("gate"), ControlPanelArn: ptr.String("arn:panel/custom"),
					Status: arcconfigtypes.StatusDeployed}},
			},
		}, nil).Once()

	lister := Route53RecoveryControlConfigSafetyRuleLister{mockSvc: mockSvc}
	resources, err := lister.List(context.TODO(), testRoute53RecoveryListerOpts)
	a.Nil(err)
	a.Len(resources, 2)

	assertion := resources[0].(*Route53RecoveryControlConfigSafetyRule)
	a.Equal("assert", assertion.String())
	a.Equal("ASSERTION", assertion.Type)
	gating := resources[1].(*Route53RecoveryControlConfigSafetyRule)
	a.Equal("gate", gating.String())
	a.Equal("GATING", gating.Type)
	mockSvc.AssertExpectations(t)
}

func Test_Mock_Route53RecoveryControlConfigSafetyRule_Remove(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockRoute53RecoveryControlConfigClient)

	mockSvc.On("DeleteSafetyRule", mock.Anything, &route53recoverycontrolconfig.DeleteSafetyRuleInput{
		SafetyRuleArn: ptr.String("arn:rule/gate"),
	}).Return(&route53recoverycontrolconfig.DeleteSafetyRuleOutput{}, nil)

	r := Route53RecoveryControlConfigSafetyRule{svc: mockSvc, ARN: ptr.String("arn:rule/gate"), Name: ptr.String("gate")}
	a.Nil(r.Remove(context.TODO()))
	mockSvc.AssertExpectations(t)
}

func Test_Mock_Route53RecoveryControlConfigSafetyRule_Properties(t *testing.T) {
	a := assert.New(t)

	r := Route53RecoveryControlConfigSafetyRule{
		ARN:             ptr.String("arn:rule/gate"),
		Name:            ptr.String("gate"),
		Type:            "GATING",
		ControlPanelARN: ptr.String("arn:panel/custom"),
		Status:          "DEPLOYED",
	}

	props := r.Properties()
	a.Equal("arn:rule/gate", props.Get("ARN"))
	a.Equal("gate", props.Get("Name"))
	a.Equal("GATING", props.Get("Type"))
	a.Equal("arn:panel/custom", props.Get("ControlPanelARN"))
	a.Equal("DEPLOYED", props.Get("Status"))
	a.Equal("gate", r.String())
}

func Test_Mock_Route53RecoveryControlConfigSafetyRule_Filter(t *testing.T) {
	a := assert.New(t)
	account := ptr.String("012345678901")

	a.Nil((&Route53RecoveryControlConfigSafetyRule{accountID: account, Owner: account, Status: "DEPLOYED"}).Filter())
	a.NotNil((&Route53RecoveryControlConfigSafetyRule{accountID: account, Owner: account,
		Status: "PENDING_DELETION"}).Filter())
}
