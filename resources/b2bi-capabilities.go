package resources

import (
	"context"
	"time"

	"github.com/aws/aws-sdk-go-v2/service/b2bi"

	"github.com/ekristen/libnuke/pkg/registry"
	"github.com/ekristen/libnuke/pkg/resource"
	"github.com/ekristen/libnuke/pkg/types"

	"github.com/ekristen/aws-nuke/v3/pkg/nuke"
)

const B2BiCapabilityResource = "B2BiCapability"

// B2BiCapabilityClient is the subset of the B2B Data Interchange API used by the capability lister and resource,
// so both can be exercised with a mock.
type B2BiCapabilityClient interface {
	ListCapabilities(ctx context.Context, params *b2bi.ListCapabilitiesInput,
		optFns ...func(*b2bi.Options)) (*b2bi.ListCapabilitiesOutput, error)
	DeleteCapability(ctx context.Context, params *b2bi.DeleteCapabilityInput,
		optFns ...func(*b2bi.Options)) (*b2bi.DeleteCapabilityOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     B2BiCapabilityResource,
		Scope:    nuke.Account,
		Resource: &B2BiCapability{},
		Lister:   &B2BiCapabilityLister{},
		// A capability cannot be deleted while a partnership still uses it.
		DependsOn: []string{
			B2BiPartnershipResource,
		},
	})
}

type B2BiCapabilityLister struct {
	mockSvc B2BiCapabilityClient
}

func (l *B2BiCapabilityLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc B2BiCapabilityClient
	if l.mockSvc != nil {
		svc = l.mockSvc
	} else {
		svc = b2bi.NewFromConfig(*opts.Config)
	}

	var resources []resource.Resource

	paginator := b2bi.NewListCapabilitiesPaginator(svc, &b2bi.ListCapabilitiesInput{})

	for paginator.HasMorePages() {
		resp, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for i := range resp.Capabilities {
			item := &resp.Capabilities[i]
			resources = append(resources, &B2BiCapability{
				svc:       svc,
				ID:        item.CapabilityId,
				Name:      item.Name,
				Type:      string(item.Type),
				CreatedAt: item.CreatedAt,
			})
		}
	}

	return resources, nil
}

type B2BiCapability struct {
	svc       B2BiCapabilityClient
	ID        *string
	Name      *string
	Type      string
	CreatedAt *time.Time
}

func (r *B2BiCapability) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteCapability(ctx, &b2bi.DeleteCapabilityInput{
		CapabilityId: r.ID,
	})
	return err
}

func (r *B2BiCapability) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *B2BiCapability) String() string {
	if r.Name != nil && *r.Name != "" {
		return *r.Name
	}
	return *r.ID
}
