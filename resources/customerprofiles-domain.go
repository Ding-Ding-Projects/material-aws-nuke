package resources

import (
	"context"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/customerprofiles"

	"github.com/ekristen/libnuke/pkg/registry"
	"github.com/ekristen/libnuke/pkg/resource"
	"github.com/ekristen/libnuke/pkg/types"

	"github.com/ekristen/aws-nuke/v3/pkg/nuke"
)

const CustomerProfilesDomainResource = "CustomerProfilesDomain"

// CustomerProfilesDomainClient is the interface for the customerprofiles operations used by the Customer
// Profiles domain lister and resource. It exists so the List and Remove paths can be exercised with a mock.
type CustomerProfilesDomainClient interface {
	ListDomains(ctx context.Context, params *customerprofiles.ListDomainsInput,
		optFns ...func(*customerprofiles.Options)) (*customerprofiles.ListDomainsOutput, error)
	DeleteDomain(ctx context.Context, params *customerprofiles.DeleteDomainInput,
		optFns ...func(*customerprofiles.Options)) (*customerprofiles.DeleteDomainOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     CustomerProfilesDomainResource,
		Scope:    nuke.Account,
		Resource: &CustomerProfilesDomain{},
		Lister:   &CustomerProfilesDomainLister{},
	})
}

type CustomerProfilesDomainLister struct {
	mockSvc CustomerProfilesDomainClient
}

func (l *CustomerProfilesDomainLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc CustomerProfilesDomainClient
	if l.mockSvc != nil {
		svc = l.mockSvc
	} else {
		svc = customerprofiles.NewFromConfig(*opts.Config)
	}

	var resources []resource.Resource

	params := &customerprofiles.ListDomainsInput{}

	for {
		resp, err := svc.ListDomains(ctx, params)
		if err != nil {
			return nil, err
		}

		for i := range resp.Items {
			item := &resp.Items[i]
			resources = append(resources, &CustomerProfilesDomain{
				svc:           svc,
				Name:          item.DomainName,
				CreatedAt:     item.CreatedAt,
				LastUpdatedAt: item.LastUpdatedAt,
				Tags:          item.Tags,
			})
		}

		if resp.NextToken == nil || *resp.NextToken == "" {
			break
		}
		params.NextToken = resp.NextToken
	}

	return resources, nil
}

// CustomerProfilesDomain represents a Customer Profiles domain.
type CustomerProfilesDomain struct {
	svc           CustomerProfilesDomainClient
	Name          *string
	CreatedAt     *time.Time
	LastUpdatedAt *time.Time
	Tags          map[string]string
}

func (r *CustomerProfilesDomain) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteDomain(ctx, &customerprofiles.DeleteDomainInput{
		DomainName: r.Name,
	})
	return err
}

func (r *CustomerProfilesDomain) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *CustomerProfilesDomain) String() string {
	return aws.ToString(r.Name)
}
