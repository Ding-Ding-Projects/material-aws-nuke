package resources

import (
	"context"
	"testing"

	"github.com/gotidy/ptr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"github.com/aws/aws-sdk-go-v2/service/rbin"
	rbintypes "github.com/aws/aws-sdk-go-v2/service/rbin/types"
)

type mockRecycleBinRuleClient struct {
	mock.Mock
}

func (m *mockRecycleBinRuleClient) ListRules(ctx context.Context,
	params *rbin.ListRulesInput, _ ...func(*rbin.Options)) (*rbin.ListRulesOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*rbin.ListRulesOutput), args.Error(1)
}

func (m *mockRecycleBinRuleClient) ListTagsForResource(ctx context.Context,
	params *rbin.ListTagsForResourceInput, _ ...func(*rbin.Options)) (*rbin.ListTagsForResourceOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*rbin.ListTagsForResourceOutput), args.Error(1)
}

func (m *mockRecycleBinRuleClient) DeleteRule(ctx context.Context,
	params *rbin.DeleteRuleInput, _ ...func(*rbin.Options)) (*rbin.DeleteRuleOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*rbin.DeleteRuleOutput), args.Error(1)
}

func Test_Mock_RecycleBinRule_List(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockRecycleBinRuleClient)

	// EBS snapshot rules come back on two pages.
	mockSvc.On("ListRules", mock.Anything, mock.MatchedBy(func(in *rbin.ListRulesInput) bool {
		return in.ResourceType == rbintypes.ResourceTypeEbsSnapshot && in.NextToken == nil
	})).Return(&rbin.ListRulesOutput{
		Rules: []rbintypes.RuleSummary{
			{
				Identifier:  ptr.String("rule-1"),
				RuleArn:     ptr.String("arn-1"),
				LockState:   rbintypes.LockStateUnlocked,
				Description: ptr.String("snapshot rule"),
				RetentionPeriod: &rbintypes.RetentionPeriod{
					RetentionPeriodValue: ptr.Int32(7),
					RetentionPeriodUnit:  rbintypes.RetentionPeriodUnitDays,
				},
			},
		},
		NextToken: ptr.String(mockNextPageToken),
	}, nil).Once()

	mockSvc.On("ListRules", mock.Anything, mock.MatchedBy(func(in *rbin.ListRulesInput) bool {
		return in.ResourceType == rbintypes.ResourceTypeEbsSnapshot && ptr.ToString(in.NextToken) == mockNextPageToken
	})).Return(&rbin.ListRulesOutput{
		Rules: []rbintypes.RuleSummary{
			{Identifier: ptr.String("rule-2"), LockState: rbintypes.LockStateLocked},
		},
	}, nil).Once()

	mockSvc.On("ListRules", mock.Anything, mock.MatchedBy(func(in *rbin.ListRulesInput) bool {
		return in.ResourceType == rbintypes.ResourceTypeEc2Image
	})).Return(&rbin.ListRulesOutput{
		Rules: []rbintypes.RuleSummary{
			{Identifier: ptr.String("rule-3"), LockState: rbintypes.LockStateUnlocked},
		},
	}, nil).Once()

	mockSvc.On("ListRules", mock.Anything, mock.MatchedBy(func(in *rbin.ListRulesInput) bool {
		return in.ResourceType == rbintypes.ResourceTypeEbsVolume
	})).Return(&rbin.ListRulesOutput{}, nil).Once()

	mockSvc.On("ListTagsForResource", mock.Anything, &rbin.ListTagsForResourceInput{
		ResourceArn: ptr.String("arn-1"),
	}).Return(&rbin.ListTagsForResourceOutput{
		Tags: []rbintypes.Tag{{Key: ptr.String("Environment"), Value: ptr.String("test")}},
	}, nil)

	lister := RecycleBinRuleLister{mockSvc: mockSvc}

	resources, err := lister.List(context.TODO(), testListerOpts)
	a.Nil(err)
	a.Len(resources, 3)

	first := resources[0].(*RecycleBinRule)
	a.Equal("rule-1", first.String())
	a.Equal("EBS_SNAPSHOT", first.ResourceType)
	a.Equal("unlocked", first.LockState)
	a.Equal(int32(7), *first.RetentionPeriodValue)
	a.Equal("DAYS", first.RetentionPeriodUnit)
	a.Equal("test", first.Tags["Environment"])

	second := resources[1].(*RecycleBinRule)
	a.Equal("rule-2", second.String())
	a.Equal("locked", second.LockState)

	third := resources[2].(*RecycleBinRule)
	a.Equal("rule-3", third.String())
	a.Equal("EC2_IMAGE", third.ResourceType)

	mockSvc.AssertExpectations(t)
}

func Test_Mock_RecycleBinRule_Remove(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockRecycleBinRuleClient)

	resource := RecycleBinRule{
		svc: mockSvc,
		ID:  ptr.String("rule-1"),
	}

	mockSvc.On("DeleteRule", mock.Anything, &rbin.DeleteRuleInput{
		Identifier: ptr.String("rule-1"),
	}).Return(&rbin.DeleteRuleOutput{}, nil)

	err := resource.Remove(context.TODO())
	a.Nil(err)
	mockSvc.AssertExpectations(t)
}

func Test_RecycleBinRule_Properties(t *testing.T) {
	a := assert.New(t)

	resource := RecycleBinRule{
		ID:                   ptr.String("rule-1"),
		ARN:                  ptr.String("arn-1"),
		ResourceType:         "EBS_SNAPSHOT",
		LockState:            "unlocked",
		Description:          ptr.String("snapshot rule"),
		RetentionPeriodValue: ptr.Int32(7),
		RetentionPeriodUnit:  "DAYS",
		Tags:                 map[string]string{"Environment": "test"},
	}

	props := resource.Properties()
	a.Equal("rule-1", props.Get("ID"))
	a.Equal("arn-1", props.Get("ARN"))
	a.Equal("EBS_SNAPSHOT", props.Get("ResourceType"))
	a.Equal("unlocked", props.Get("LockState"))
	a.Equal("snapshot rule", props.Get("Description"))
	a.Equal("7", props.Get("RetentionPeriodValue"))
	a.Equal("DAYS", props.Get("RetentionPeriodUnit"))
	a.Equal("test", props.Get("tag:Environment"))
}

func Test_RecycleBinRule_String(t *testing.T) {
	a := assert.New(t)

	resource := RecycleBinRule{ID: ptr.String("rule-1")}
	a.Equal("rule-1", resource.String())
}

func Test_RecycleBinRule_Filter(t *testing.T) {
	cases := []struct {
		name      string
		lockState string
		expectErr bool
	}{
		{name: "unlocked", lockState: "unlocked", expectErr: false},
		{name: "no lock configuration", lockState: "", expectErr: false},
		{name: "locked", lockState: "locked", expectErr: true},
		{name: "pending unlock", lockState: "pending_unlock", expectErr: true},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			resource := RecycleBinRule{ID: ptr.String("rule-1"), LockState: tc.lockState}
			err := resource.Filter()
			if tc.expectErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}
