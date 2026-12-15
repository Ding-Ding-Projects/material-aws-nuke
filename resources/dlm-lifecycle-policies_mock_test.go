package resources

import (
	"context"
	"testing"

	"github.com/gotidy/ptr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"github.com/aws/aws-sdk-go-v2/service/dlm"
	dlmtypes "github.com/aws/aws-sdk-go-v2/service/dlm/types"
)

type mockDLMLifecyclePolicyClient struct {
	mock.Mock
}

func (m *mockDLMLifecyclePolicyClient) GetLifecyclePolicies(ctx context.Context, params *dlm.GetLifecyclePoliciesInput,
	_ ...func(*dlm.Options)) (*dlm.GetLifecyclePoliciesOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*dlm.GetLifecyclePoliciesOutput), args.Error(1)
}

func (m *mockDLMLifecyclePolicyClient) DeleteLifecyclePolicy(ctx context.Context, params *dlm.DeleteLifecyclePolicyInput,
	_ ...func(*dlm.Options)) (*dlm.DeleteLifecyclePolicyOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*dlm.DeleteLifecyclePolicyOutput), args.Error(1)
}

func Test_Mock_DLMLifecyclePolicy_List(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockDLMLifecyclePolicyClient)

	mockSvc.On("GetLifecyclePolicies", mock.Anything, &dlm.GetLifecyclePoliciesInput{}).
		Return(&dlm.GetLifecyclePoliciesOutput{
			Policies: []dlmtypes.LifecyclePolicySummary{
				{
					PolicyId:   ptr.String("policy-1"),
					PolicyType: dlmtypes.PolicyTypeValuesEbsSnapshotManagement,
					State:      dlmtypes.GettablePolicyStateValuesEnabled,
					Tags:       map[string]string{"Environment": "test"},
				},
				{
					PolicyId:      ptr.String("policy-2"),
					DefaultPolicy: ptr.Bool(true),
				},
			},
		}, nil).Once()

	lister := DLMLifecyclePolicyLister{mockSvc: mockSvc}
	resources, err := lister.List(context.TODO(), testListerOpts)
	a.Nil(err)
	a.Len(resources, 2)

	first := resources[0].(*DLMLifecyclePolicy)
	a.Equal("EBS_SNAPSHOT_MANAGEMENT", first.PolicyType)
	a.Equal("test", first.Tags["Environment"])
	a.True(*resources[1].(*DLMLifecyclePolicy).DefaultPolicy)
	mockSvc.AssertExpectations(t)
}

func Test_Mock_DLMLifecyclePolicy_Remove(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockDLMLifecyclePolicyClient)

	mockSvc.On("DeleteLifecyclePolicy", mock.Anything, &dlm.DeleteLifecyclePolicyInput{
		PolicyId: ptr.String("policy-1"),
	}).Return(&dlm.DeleteLifecyclePolicyOutput{}, nil).Once()

	r := DLMLifecyclePolicy{svc: mockSvc, PolicyID: ptr.String("policy-1")}
	a.Nil(r.Remove(context.TODO()))
	mockSvc.AssertExpectations(t)
}

func Test_DLMLifecyclePolicy_Properties(t *testing.T) {
	a := assert.New(t)

	r := DLMLifecyclePolicy{
		PolicyID:      ptr.String("policy-1"),
		Description:   ptr.String("daily snapshots"),
		PolicyType:    "EBS_SNAPSHOT_MANAGEMENT",
		State:         "ENABLED",
		DefaultPolicy: ptr.Bool(false),
		Tags:          map[string]string{"Environment": "test"},
	}

	props := r.Properties()
	a.Equal("policy-1", props.Get("PolicyID"))
	a.Equal("daily snapshots", props.Get("Description"))
	a.Equal("ENABLED", props.Get("State"))
	a.Equal("false", props.Get("DefaultPolicy"))
	a.Equal("test", props.Get("tag:Environment"))
	a.Equal("policy-1", r.String())
}
