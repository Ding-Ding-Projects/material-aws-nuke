package resources

import (
	"context"
	"testing"
	"time"

	"github.com/gotidy/ptr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"github.com/aws/aws-sdk-go-v2/service/mailmanager"
	mailmanagertypes "github.com/aws/aws-sdk-go-v2/service/mailmanager/types"
)

type mockMailManagerRuleSetClient struct {
	mock.Mock
}

func (m *mockMailManagerRuleSetClient) ListRuleSets(ctx context.Context,
	params *mailmanager.ListRuleSetsInput, _ ...func(*mailmanager.Options),
) (*mailmanager.ListRuleSetsOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*mailmanager.ListRuleSetsOutput), args.Error(1)
}

func (m *mockMailManagerRuleSetClient) DeleteRuleSet(ctx context.Context,
	params *mailmanager.DeleteRuleSetInput, _ ...func(*mailmanager.Options),
) (*mailmanager.DeleteRuleSetOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*mailmanager.DeleteRuleSetOutput), args.Error(1)
}

func Test_Mock_MailManagerRuleSet_List(t *testing.T) {
	a := assert.New(t)
	testTime := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	mockSvc := new(mockMailManagerRuleSetClient)

	mockSvc.On("ListRuleSets", mock.Anything, mock.MatchedBy(func(in *mailmanager.ListRuleSetsInput) bool {
		return in.NextToken == nil
	})).Return(&mailmanager.ListRuleSetsOutput{
		RuleSets: []mailmanagertypes.RuleSet{
			{
				RuleSetId:            ptr.String("id-1"),
				RuleSetName:          ptr.String("name-1"),
				LastModificationDate: &testTime,
			},
		},
		NextToken: ptr.String(mockNextPageToken),
	}, nil).Once()

	mockSvc.On("ListRuleSets", mock.Anything, mock.MatchedBy(func(in *mailmanager.ListRuleSetsInput) bool {
		return ptr.ToString(in.NextToken) == mockNextPageToken
	})).Return(&mailmanager.ListRuleSetsOutput{
		RuleSets: []mailmanagertypes.RuleSet{
			{
				RuleSetId:            ptr.String("id-2"),
				RuleSetName:          ptr.String("name-2"),
				LastModificationDate: &testTime,
			},
		},
	}, nil).Once()

	lister := MailManagerRuleSetLister{mockSvc: mockSvc}

	resources, err := lister.List(context.TODO(), testListerOpts)
	a.Nil(err)
	a.Len(resources, 2)

	first := resources[0].(*MailManagerRuleSet)
	a.Equal("id-1", ptr.ToString(first.ID))
	a.Equal("name-1", ptr.ToString(first.Name))

	second := resources[1].(*MailManagerRuleSet)
	a.Equal("name-2", second.String())

	mockSvc.AssertExpectations(t)
}

func Test_Mock_MailManagerRuleSet_Remove(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockMailManagerRuleSetClient)

	resource := MailManagerRuleSet{
		svc: mockSvc,
		ID:  ptr.String("id-1"),
	}

	mockSvc.On("DeleteRuleSet", mock.Anything, &mailmanager.DeleteRuleSetInput{
		RuleSetId: resource.ID,
	}).Return(&mailmanager.DeleteRuleSetOutput{}, nil)

	err := resource.Remove(context.TODO())
	a.Nil(err)
	mockSvc.AssertExpectations(t)
}

func Test_MailManagerRuleSet_Properties(t *testing.T) {
	a := assert.New(t)
	testTime := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)

	resource := MailManagerRuleSet{
		ID:             ptr.String("id-1"),
		Name:           ptr.String("name-1"),
		LastModifiedAt: &testTime,
	}

	props := resource.Properties()
	a.Equal("id-1", props.Get("ID"))
	a.Equal("name-1", props.Get("Name"))
	a.Equal(testTime.Format(time.RFC3339), props.Get("LastModifiedAt"))
}

func Test_MailManagerRuleSet_String(t *testing.T) {
	a := assert.New(t)

	resource := MailManagerRuleSet{
		Name: ptr.String("name-1"),
	}

	a.Equal("name-1", resource.String())
}

func Test_MailManagerRuleSet_DependsOn(t *testing.T) {
	a := assert.New(t)

	resource := MailManagerRuleSet{}
	a.Equal([]string{
		MailManagerIngressPointResource,
	}, resource.DependsOn())
}
