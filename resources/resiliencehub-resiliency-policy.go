package resources

import (
	"context"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/resiliencehub"

	"github.com/ekristen/libnuke/pkg/registry"
	"github.com/ekristen/libnuke/pkg/resource"
	"github.com/ekristen/libnuke/pkg/types"

	"github.com/ekristen/aws-nuke/v3/pkg/nuke"
)

const ResilienceHubResiliencyPolicyResource = "ResilienceHubResiliencyPolicy"

// ResilienceHubResiliencyPolicyClient is the subset of the Resilience Hub API used by the
// resiliency policy lister and resource.
type ResilienceHubResiliencyPolicyClient interface {
	ListResiliencyPolicies(ctx context.Context, params *resiliencehub.ListResiliencyPoliciesInput,
		optFns ...func(*resiliencehub.Options)) (*resiliencehub.ListResiliencyPoliciesOutput, error)
	DeleteResiliencyPolicy(ctx context.Context, params *resiliencehub.DeleteResiliencyPolicyInput,
		optFns ...func(*resiliencehub.Options)) (*resiliencehub.DeleteResiliencyPolicyOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     ResilienceHubResiliencyPolicyResource,
		Scope:    nuke.Account,
		Resource: &ResilienceHubResiliencyPolicy{},
		Lister:   &ResilienceHubResiliencyPolicyLister{},
		// A policy that is still attached to an application cannot be deleted.
		DependsOn: []string{
			ResilienceHubAppResource,
		},
	})
}

type ResilienceHubResiliencyPolicyLister struct {
	mockSvc ResilienceHubResiliencyPolicyClient
}

// List returns the customer-created resiliency policies. The AWS suggested policies are served by a
// separate API (ListSuggestedResiliencyPolicies) and are not included here.
func (l *ResilienceHubResiliencyPolicyLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc ResilienceHubResiliencyPolicyClient
	if l.mockSvc != nil {
		svc = l.mockSvc
	} else {
		svc = resiliencehub.NewFromConfig(*opts.Config)
	}

	var resources []resource.Resource

	paginator := resiliencehub.NewListResiliencyPoliciesPaginator(svc, &resiliencehub.ListResiliencyPoliciesInput{
		MaxResults: aws.Int32(100),
	})

	for paginator.HasMorePages() {
		resp, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for i := range resp.ResiliencyPolicies {
			policy := &resp.ResiliencyPolicies[i]
			resources = append(resources, &ResilienceHubResiliencyPolicy{
				svc:          svc,
				ARN:          policy.PolicyArn,
				Name:         policy.PolicyName,
				Tier:         string(policy.Tier),
				CreationTime: policy.CreationTime,
				Tags:         policy.Tags,
			})
		}
	}

	return resources, nil
}

type ResilienceHubResiliencyPolicy struct {
	svc          ResilienceHubResiliencyPolicyClient
	ARN          *string
	Name         *string
	Tier         string
	CreationTime *time.Time
	Tags         map[string]string
}

func (r *ResilienceHubResiliencyPolicy) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteResiliencyPolicy(ctx, &resiliencehub.DeleteResiliencyPolicyInput{
		PolicyArn: r.ARN,
	})
	return err
}

func (r *ResilienceHubResiliencyPolicy) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *ResilienceHubResiliencyPolicy) String() string {
	return *r.Name
}
