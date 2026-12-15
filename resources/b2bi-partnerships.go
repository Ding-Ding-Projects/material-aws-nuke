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

const B2BiPartnershipResource = "B2BiPartnership"

// B2BiPartnershipClient is the subset of the B2B Data Interchange API used by the partnership lister and resource,
// so both can be exercised with a mock.
type B2BiPartnershipClient interface {
	ListPartnerships(ctx context.Context, params *b2bi.ListPartnershipsInput,
		optFns ...func(*b2bi.Options)) (*b2bi.ListPartnershipsOutput, error)
	DeletePartnership(ctx context.Context, params *b2bi.DeletePartnershipInput,
		optFns ...func(*b2bi.Options)) (*b2bi.DeletePartnershipOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     B2BiPartnershipResource,
		Scope:    nuke.Account,
		Resource: &B2BiPartnership{},
		Lister:   &B2BiPartnershipLister{},
	})
}

type B2BiPartnershipLister struct {
	mockSvc B2BiPartnershipClient
}

func (l *B2BiPartnershipLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc B2BiPartnershipClient
	if l.mockSvc != nil {
		svc = l.mockSvc
	} else {
		svc = b2bi.NewFromConfig(*opts.Config)
	}

	var resources []resource.Resource

	paginator := b2bi.NewListPartnershipsPaginator(svc, &b2bi.ListPartnershipsInput{})

	for paginator.HasMorePages() {
		resp, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for i := range resp.Partnerships {
			item := &resp.Partnerships[i]
			resources = append(resources, &B2BiPartnership{
				svc:              svc,
				ID:               item.PartnershipId,
				Name:             item.Name,
				ProfileID:        item.ProfileId,
				TradingPartnerID: item.TradingPartnerId,
				CreatedAt:        item.CreatedAt,
			})
		}
	}

	return resources, nil
}

type B2BiPartnership struct {
	svc              B2BiPartnershipClient
	ID               *string
	Name             *string
	ProfileID        *string
	TradingPartnerID *string
	CreatedAt        *time.Time
}

func (r *B2BiPartnership) Remove(ctx context.Context) error {
	_, err := r.svc.DeletePartnership(ctx, &b2bi.DeletePartnershipInput{
		PartnershipId: r.ID,
	})
	return err
}

func (r *B2BiPartnership) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *B2BiPartnership) String() string {
	if r.Name != nil && *r.Name != "" {
		return *r.Name
	}
	return *r.ID
}
