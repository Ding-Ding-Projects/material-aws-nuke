package resources

import (
	"context"
	"testing"
	"time"

	"github.com/gotidy/ptr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"github.com/aws/aws-sdk-go-v2/service/resiliencehub"
	resiliencehubtypes "github.com/aws/aws-sdk-go-v2/service/resiliencehub/types"
)

type mockResilienceHubResiliencyPolicyClient struct {
	mock.Mock
}

func (m *mockResilienceHubResiliencyPolicyClient) ListResiliencyPolicies(ctx context.Context,
	params *resiliencehub.ListResiliencyPoliciesInput,
	_ ...func(*resiliencehub.Options)) (*resiliencehub.ListResiliencyPoliciesOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*resiliencehub.ListResiliencyPoliciesOutput), args.Error(1)
}

func (m *mockResilienceHubResiliencyPolicyClient) DeleteResiliencyPolicy(ctx context.Context,
	params *resiliencehub.DeleteResiliencyPolicyInput,
	_ ...func(*resiliencehub.Options)) (*resiliencehub.DeleteResiliencyPolicyOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*resiliencehub.DeleteResiliencyPolicyOutput), args.Error(1)
}

func Test_Mock_ResilienceHubResiliencyPolicy_List(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockResilienceHubResiliencyPolicyClient)

	mockSvc.On("ListResiliencyPolicies", mock.Anything,
		mock.MatchedBy(func(in *resiliencehub.ListResiliencyPoliciesInput) bool { return in.NextToken == nil })).
		Return(&resiliencehub.ListResiliencyPoliciesOutput{
			ResiliencyPolicies: []resiliencehubtypes.ResiliencyPolicy{
				{PolicyArn: ptr.String("arn:policy/one"), PolicyName: ptr.String("one"),
					Tier: resiliencehubtypes.ResiliencyPolicyTierCritical, Tags: map[string]string{"Env": "test"}},
			},
			NextToken: ptr.String(mockNextPageToken),
		}, nil).Once()
	mockSvc.On("ListResiliencyPolicies", mock.Anything,
		mock.MatchedBy(func(in *resiliencehub.ListResiliencyPoliciesInput) bool {
			return in.NextToken != nil && *in.NextToken == mockNextPageToken
		})).
		Return(&resiliencehub.ListResiliencyPoliciesOutput{
			ResiliencyPolicies: []resiliencehubtypes.ResiliencyPolicy{
				{PolicyArn: ptr.String("arn:policy/two"), PolicyName: ptr.String("two")},
			},
		}, nil).Once()

	lister := ResilienceHubResiliencyPolicyLister{mockSvc: mockSvc}
	resources, err := lister.List(context.TODO(), testListerOpts)
	a.Nil(err)
	a.Len(resources, 2)
	first := resources[0].(*ResilienceHubResiliencyPolicy)
	a.Equal("one", first.String())
	a.Equal("test", first.Tags["Env"])
	a.Equal("two", resources[1].(*ResilienceHubResiliencyPolicy).String())
	mockSvc.AssertExpectations(t)
}

func Test_Mock_ResilienceHubResiliencyPolicy_Remove(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockResilienceHubResiliencyPolicyClient)

	mockSvc.On("DeleteResiliencyPolicy", mock.Anything, &resiliencehub.DeleteResiliencyPolicyInput{
		PolicyArn: ptr.String("arn:policy/one"),
	}).Return(&resiliencehub.DeleteResiliencyPolicyOutput{}, nil)

	r := ResilienceHubResiliencyPolicy{svc: mockSvc, ARN: ptr.String("arn:policy/one"), Name: ptr.String("one")}
	a.Nil(r.Remove(context.TODO()))
	mockSvc.AssertExpectations(t)
}

func Test_Mock_ResilienceHubResiliencyPolicy_Properties(t *testing.T) {
	a := assert.New(t)
	now := time.Now().UTC()

	r := ResilienceHubResiliencyPolicy{
		ARN:          ptr.String("arn:policy/one"),
		Name:         ptr.String("one"),
		Tier:         "Critical",
		CreationTime: &now,
		Tags:         map[string]string{"Env": "test"},
	}

	props := r.Properties()
	a.Equal("arn:policy/one", props.Get("ARN"))
	a.Equal("one", props.Get("Name"))
	a.Equal("Critical", props.Get("Tier"))
	a.Equal(now.Format(time.RFC3339), props.Get("CreationTime"))
	a.Equal("test", props.Get("tag:Env"))
	a.Equal("one", r.String())
}
