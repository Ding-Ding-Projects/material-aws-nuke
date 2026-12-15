package resources

import (
	"context"

	"github.com/gotidy/ptr"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/outposts"

	"github.com/ekristen/libnuke/pkg/registry"
	"github.com/ekristen/libnuke/pkg/resource"
	"github.com/ekristen/libnuke/pkg/types"

	"github.com/ekristen/aws-nuke/v3/pkg/nuke"
)

const OutpostsOutpostResource = "OutpostsOutpost"

// OutpostsOutpostClient is the interface for the outposts operations
// that the OutpostsOutpost lister and resource use. It exists so the List and Remove paths
// can be exercised with a mock.
type OutpostsOutpostClient interface {
	ListOutposts(ctx context.Context,
		params *outposts.ListOutpostsInput, optFns ...func(*outposts.Options),
	) (*outposts.ListOutpostsOutput, error)
	DeleteOutpost(ctx context.Context,
		params *outposts.DeleteOutpostInput, optFns ...func(*outposts.Options),
	) (*outposts.DeleteOutpostOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     OutpostsOutpostResource,
		Scope:    nuke.Account,
		Resource: &OutpostsOutpost{},
		Lister:   &OutpostsOutpostLister{},
	})
}

type OutpostsOutpostLister struct {
	mockSvc OutpostsOutpostClient
}

// List returns the Outposts owned by this account. Outposts shared with this account through
// AWS RAM are skipped, because only the owner can delete them.
func (l *OutpostsOutpostLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc OutpostsOutpostClient
	if l.mockSvc != nil {
		svc = l.mockSvc
	} else {
		svc = outposts.NewFromConfig(*opts.Config)
	}

	var resources []resource.Resource

	paginator := outposts.NewListOutpostsPaginator(svc, &outposts.ListOutpostsInput{
		MaxResults: aws.Int32(100),
	})

	for paginator.HasMorePages() {
		resp, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for i := range resp.Outposts {
			item := &resp.Outposts[i]
			if item.OwnerId != nil && opts.AccountID != nil && *item.OwnerId != *opts.AccountID {
				continue
			}

			newResource := &OutpostsOutpost{
				svc:              svc,
				ID:               item.OutpostId,
				Name:             item.Name,
				ARN:              item.OutpostArn,
				OwnerID:          item.OwnerId,
				SiteID:           item.SiteId,
				AvailabilityZone: item.AvailabilityZone,
				LifeCycleStatus:  item.LifeCycleStatus,
				Description:      item.Description,
				Tags:             item.Tags,
			}

			resources = append(resources, newResource)
		}
	}

	return resources, nil
}

type OutpostsOutpost struct {
	svc              OutpostsOutpostClient
	ID               *string
	Name             *string
	ARN              *string
	OwnerID          *string
	SiteID           *string
	AvailabilityZone *string
	LifeCycleStatus  *string
	Description      *string
	Tags             map[string]string
}

func (r *OutpostsOutpost) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteOutpost(ctx, &outposts.DeleteOutpostInput{
		OutpostId: r.ID,
	})
	return err
}

func (r *OutpostsOutpost) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *OutpostsOutpost) String() string {
	return ptr.ToString(r.Name)
}
