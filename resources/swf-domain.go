package resources

import (
	"context"

	"github.com/aws/aws-sdk-go-v2/service/swf"
	swftypes "github.com/aws/aws-sdk-go-v2/service/swf/types"

	"github.com/ekristen/libnuke/pkg/registry"
	"github.com/ekristen/libnuke/pkg/resource"
	"github.com/ekristen/libnuke/pkg/types"

	"github.com/ekristen/aws-nuke/v3/pkg/nuke"
)

const SWFDomainResource = "SWFDomain"

// SWFClient is the subset of the Amazon SWF API used by the domain, workflow type and activity type
// handlers.
type SWFClient interface {
	ListDomains(ctx context.Context, params *swf.ListDomainsInput,
		optFns ...func(*swf.Options)) (*swf.ListDomainsOutput, error)
	DeprecateDomain(ctx context.Context, params *swf.DeprecateDomainInput,
		optFns ...func(*swf.Options)) (*swf.DeprecateDomainOutput, error)
	ListWorkflowTypes(ctx context.Context, params *swf.ListWorkflowTypesInput,
		optFns ...func(*swf.Options)) (*swf.ListWorkflowTypesOutput, error)
	DeprecateWorkflowType(ctx context.Context, params *swf.DeprecateWorkflowTypeInput,
		optFns ...func(*swf.Options)) (*swf.DeprecateWorkflowTypeOutput, error)
	DeleteWorkflowType(ctx context.Context, params *swf.DeleteWorkflowTypeInput,
		optFns ...func(*swf.Options)) (*swf.DeleteWorkflowTypeOutput, error)
	ListActivityTypes(ctx context.Context, params *swf.ListActivityTypesInput,
		optFns ...func(*swf.Options)) (*swf.ListActivityTypesOutput, error)
	DeprecateActivityType(ctx context.Context, params *swf.DeprecateActivityTypeInput,
		optFns ...func(*swf.Options)) (*swf.DeprecateActivityTypeOutput, error)
	DeleteActivityType(ctx context.Context, params *swf.DeleteActivityTypeInput,
		optFns ...func(*swf.Options)) (*swf.DeleteActivityTypeOutput, error)
}

// swfPageSize is the largest page SWF list operations accept.
const swfPageSize = 1000

// newSWFClient returns the mock when one is set, otherwise a real client.
func newSWFClient(mockSvc SWFClient, opts *nuke.ListerOpts) SWFClient {
	if mockSvc != nil {
		return mockSvc
	}
	return swf.NewFromConfig(*opts.Config)
}

// listSWFDomains returns the domains with the given registration status.
func listSWFDomains(ctx context.Context, svc SWFClient, status swftypes.RegistrationStatus) ([]swftypes.DomainInfo, error) {
	var domains []swftypes.DomainInfo

	paginator := swf.NewListDomainsPaginator(svc, &swf.ListDomainsInput{
		RegistrationStatus: status,
		MaximumPageSize:    swfPageSize,
	})

	for paginator.HasMorePages() {
		resp, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}
		domains = append(domains, resp.DomainInfos...)
	}

	return domains, nil
}

// listAllSWFDomainNames returns the names of both registered and deprecated domains. Workflow and
// activity types stay in a domain after it is deprecated and can still be deleted, so the type
// listers look in both.
func listAllSWFDomainNames(ctx context.Context, svc SWFClient) ([]*string, error) {
	var names []*string

	for _, status := range []swftypes.RegistrationStatus{
		swftypes.RegistrationStatusRegistered,
		swftypes.RegistrationStatusDeprecated,
	} {
		domains, err := listSWFDomains(ctx, svc, status)
		if err != nil {
			return nil, err
		}
		for i := range domains {
			names = append(names, domains[i].Name)
		}
	}

	return names, nil
}

func init() {
	registry.Register(&registry.Registration{
		Name:     SWFDomainResource,
		Scope:    nuke.Account,
		Resource: &SWFDomain{},
		Lister:   &SWFDomainLister{},
		// Remove the types first, while the domain is still registered.
		DependsOn: []string{
			SWFWorkflowTypeResource,
			SWFActivityTypeResource,
		},
	})
}

type SWFDomainLister struct {
	mockSvc SWFClient
}

// List returns the registered domains only. SWF has no API to delete a domain: the most that can
// be done is to deprecate it, after which it cannot start new executions or register new types and
// the service keeps it as DEPRECATED. Deprecated domains are not listed, because there is nothing
// further that can be done to them.
func (l *SWFDomainLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)
	svc := newSWFClient(l.mockSvc, opts)

	var resources []resource.Resource

	domains, err := listSWFDomains(ctx, svc, swftypes.RegistrationStatusRegistered)
	if err != nil {
		return nil, err
	}

	for i := range domains {
		domain := &domains[i]
		resources = append(resources, &SWFDomain{
			svc:         svc,
			Name:        domain.Name,
			ARN:         domain.Arn,
			Status:      string(domain.Status),
			Description: domain.Description,
		})
	}

	return resources, nil
}

type SWFDomain struct {
	svc         SWFClient
	Name        *string
	ARN         *string
	Status      string
	Description *string
}

// Remove deprecates the domain, which is the terminal state SWF offers. The domain name stays
// reserved and the domain remains visible with the DEPRECATED status.
func (r *SWFDomain) Remove(ctx context.Context) error {
	_, err := r.svc.DeprecateDomain(ctx, &swf.DeprecateDomainInput{
		Name: r.Name,
	})
	return err
}

func (r *SWFDomain) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *SWFDomain) String() string {
	return *r.Name
}
