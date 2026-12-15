package resources

import (
	"context"

	"github.com/gotidy/ptr"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/mailmanager"

	"github.com/ekristen/libnuke/pkg/registry"
	"github.com/ekristen/libnuke/pkg/resource"
	"github.com/ekristen/libnuke/pkg/types"

	"github.com/ekristen/aws-nuke/v3/pkg/nuke"
)

const MailManagerTrafficPolicyResource = "MailManagerTrafficPolicy"

// MailManagerTrafficPolicyClient is the interface for the mailmanager operations
// that the MailManagerTrafficPolicy lister and resource use. It exists so the List and Remove paths
// can be exercised with a mock.
type MailManagerTrafficPolicyClient interface {
	ListTrafficPolicies(ctx context.Context,
		params *mailmanager.ListTrafficPoliciesInput, optFns ...func(*mailmanager.Options),
	) (*mailmanager.ListTrafficPoliciesOutput, error)
	DeleteTrafficPolicy(ctx context.Context,
		params *mailmanager.DeleteTrafficPolicyInput, optFns ...func(*mailmanager.Options),
	) (*mailmanager.DeleteTrafficPolicyOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     MailManagerTrafficPolicyResource,
		Scope:    nuke.Account,
		Resource: &MailManagerTrafficPolicy{},
		Lister:   &MailManagerTrafficPolicyLister{},
	})
}

type MailManagerTrafficPolicyLister struct {
	mockSvc MailManagerTrafficPolicyClient
}

func (l *MailManagerTrafficPolicyLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc MailManagerTrafficPolicyClient
	if l.mockSvc != nil {
		svc = l.mockSvc
	} else {
		svc = mailmanager.NewFromConfig(*opts.Config)
	}

	var resources []resource.Resource

	paginator := mailmanager.NewListTrafficPoliciesPaginator(svc, &mailmanager.ListTrafficPoliciesInput{
		PageSize: aws.Int32(50),
	})

	for paginator.HasMorePages() {
		resp, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for i := range resp.TrafficPolicies {
			item := &resp.TrafficPolicies[i]
			newResource := &MailManagerTrafficPolicy{
				svc:           svc,
				ID:            item.TrafficPolicyId,
				Name:          item.TrafficPolicyName,
				DefaultAction: string(item.DefaultAction),
			}

			resources = append(resources, newResource)
		}
	}

	return resources, nil
}

type MailManagerTrafficPolicy struct {
	svc           MailManagerTrafficPolicyClient
	ID            *string
	Name          *string
	DefaultAction string
}

func (r *MailManagerTrafficPolicy) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteTrafficPolicy(ctx, &mailmanager.DeleteTrafficPolicyInput{
		TrafficPolicyId: r.ID,
	})
	return err
}

// DependsOn returns the resource types that must be removed before this one.
func (r *MailManagerTrafficPolicy) DependsOn() []string {
	return []string{
		MailManagerIngressPointResource,
	}
}

func (r *MailManagerTrafficPolicy) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *MailManagerTrafficPolicy) String() string {
	return ptr.ToString(r.Name)
}
