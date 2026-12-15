package resources

import (
	"context"
	"testing"

	"github.com/gotidy/ptr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"github.com/aws/aws-sdk-go-v2/service/mailmanager"
	mailmanagertypes "github.com/aws/aws-sdk-go-v2/service/mailmanager/types"
)

type mockMailManagerTrafficPolicyClient struct {
	mock.Mock
}

func (m *mockMailManagerTrafficPolicyClient) ListTrafficPolicies(ctx context.Context,
	params *mailmanager.ListTrafficPoliciesInput, _ ...func(*mailmanager.Options),
) (*mailmanager.ListTrafficPoliciesOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*mailmanager.ListTrafficPoliciesOutput), args.Error(1)
}

func (m *mockMailManagerTrafficPolicyClient) DeleteTrafficPolicy(ctx context.Context,
	params *mailmanager.DeleteTrafficPolicyInput, _ ...func(*mailmanager.Options),
) (*mailmanager.DeleteTrafficPolicyOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*mailmanager.DeleteTrafficPolicyOutput), args.Error(1)
}

func Test_Mock_MailManagerTrafficPolicy_List(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockMailManagerTrafficPolicyClient)

	mockSvc.On("ListTrafficPolicies", mock.Anything, mock.MatchedBy(func(in *mailmanager.ListTrafficPoliciesInput) bool {
		return in.NextToken == nil
	})).Return(&mailmanager.ListTrafficPoliciesOutput{
		TrafficPolicies: []mailmanagertypes.TrafficPolicy{
			{
				TrafficPolicyId:   ptr.String("id-1"),
				TrafficPolicyName: ptr.String("name-1"),
				DefaultAction:     mailmanagertypes.AcceptActionAllow,
			},
		},
		NextToken: ptr.String(mockNextPageToken),
	}, nil).Once()

	mockSvc.On("ListTrafficPolicies", mock.Anything, mock.MatchedBy(func(in *mailmanager.ListTrafficPoliciesInput) bool {
		return ptr.ToString(in.NextToken) == mockNextPageToken
	})).Return(&mailmanager.ListTrafficPoliciesOutput{
		TrafficPolicies: []mailmanagertypes.TrafficPolicy{
			{
				TrafficPolicyId:   ptr.String("id-2"),
				TrafficPolicyName: ptr.String("name-2"),
				DefaultAction:     mailmanagertypes.AcceptActionAllow,
			},
		},
	}, nil).Once()

	lister := MailManagerTrafficPolicyLister{mockSvc: mockSvc}

	resources, err := lister.List(context.TODO(), testListerOpts)
	a.Nil(err)
	a.Len(resources, 2)

	first := resources[0].(*MailManagerTrafficPolicy)
	a.Equal("id-1", ptr.ToString(first.ID))
	a.Equal("name-1", ptr.ToString(first.Name))
	a.Equal(string(mailmanagertypes.AcceptActionAllow), first.DefaultAction)

	second := resources[1].(*MailManagerTrafficPolicy)
	a.Equal("name-2", second.String())

	mockSvc.AssertExpectations(t)
}

func Test_Mock_MailManagerTrafficPolicy_Remove(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockMailManagerTrafficPolicyClient)

	resource := MailManagerTrafficPolicy{
		svc: mockSvc,
		ID:  ptr.String("id-1"),
	}

	mockSvc.On("DeleteTrafficPolicy", mock.Anything, &mailmanager.DeleteTrafficPolicyInput{
		TrafficPolicyId: resource.ID,
	}).Return(&mailmanager.DeleteTrafficPolicyOutput{}, nil)

	err := resource.Remove(context.TODO())
	a.Nil(err)
	mockSvc.AssertExpectations(t)
}

func Test_MailManagerTrafficPolicy_Properties(t *testing.T) {
	a := assert.New(t)

	resource := MailManagerTrafficPolicy{
		ID:            ptr.String("id-1"),
		Name:          ptr.String("name-1"),
		DefaultAction: string(mailmanagertypes.AcceptActionAllow),
	}

	props := resource.Properties()
	a.Equal("id-1", props.Get("ID"))
	a.Equal("name-1", props.Get("Name"))
	a.Equal(string(mailmanagertypes.AcceptActionAllow), props.Get("DefaultAction"))
}

func Test_MailManagerTrafficPolicy_String(t *testing.T) {
	a := assert.New(t)

	resource := MailManagerTrafficPolicy{
		Name: ptr.String("name-1"),
	}

	a.Equal("name-1", resource.String())
}

func Test_MailManagerTrafficPolicy_DependsOn(t *testing.T) {
	a := assert.New(t)

	resource := MailManagerTrafficPolicy{}
	a.Equal([]string{
		MailManagerIngressPointResource,
	}, resource.DependsOn())
}
