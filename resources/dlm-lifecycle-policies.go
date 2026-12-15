package resources

import (
	"context"

	"github.com/aws/aws-sdk-go-v2/service/dlm"

	"github.com/ekristen/libnuke/pkg/registry"
	"github.com/ekristen/libnuke/pkg/resource"
	"github.com/ekristen/libnuke/pkg/types"

	"github.com/ekristen/aws-nuke/v3/pkg/nuke"
)

const DLMLifecyclePolicyResource = "DLMLifecyclePolicy"

// DLMLifecyclePolicyClient is the subset of the Data Lifecycle Manager API used by the lifecycle
// policy lister and resource.
type DLMLifecyclePolicyClient interface {
	GetLifecyclePolicies(ctx context.Context, params *dlm.GetLifecyclePoliciesInput,
		optFns ...func(*dlm.Options)) (*dlm.GetLifecyclePoliciesOutput, error)
	DeleteLifecyclePolicy(ctx context.Context, params *dlm.DeleteLifecyclePolicyInput,
		optFns ...func(*dlm.Options)) (*dlm.DeleteLifecyclePolicyOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     DLMLifecyclePolicyResource,
		Scope:    nuke.Account,
		Resource: &DLMLifecyclePolicy{},
		Lister:   &DLMLifecyclePolicyLister{},
	})
}

type DLMLifecyclePolicyLister struct {
	mockSvc DLMLifecyclePolicyClient
}

// List returns every lifecycle policy in the region. GetLifecyclePolicies is not paginated and
// returns all policies, including the default policies for EBS snapshots and EBS-backed AMIs.
func (l *DLMLifecyclePolicyLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc DLMLifecyclePolicyClient
	if l.mockSvc != nil {
		svc = l.mockSvc
	} else {
		svc = dlm.NewFromConfig(*opts.Config)
	}

	resp, err := svc.GetLifecyclePolicies(ctx, &dlm.GetLifecyclePoliciesInput{})
	if err != nil {
		return nil, err
	}

	var resources []resource.Resource
	for _, policy := range resp.Policies {
		resources = append(resources, &DLMLifecyclePolicy{
			svc:           svc,
			PolicyID:      policy.PolicyId,
			Description:   policy.Description,
			PolicyType:    string(policy.PolicyType),
			State:         string(policy.State),
			DefaultPolicy: policy.DefaultPolicy,
			Tags:          policy.Tags,
		})
	}

	return resources, nil
}

type DLMLifecyclePolicy struct {
	svc           DLMLifecyclePolicyClient
	PolicyID      *string
	Description   *string
	PolicyType    string
	State         string
	DefaultPolicy *bool
	Tags          map[string]string
}

func (r *DLMLifecyclePolicy) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteLifecyclePolicy(ctx, &dlm.DeleteLifecyclePolicyInput{
		PolicyId: r.PolicyID,
	})
	return err
}

func (r *DLMLifecyclePolicy) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *DLMLifecyclePolicy) String() string {
	return *r.PolicyID
}
