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

const OutpostsSiteResource = "OutpostsSite"

// OutpostsSiteClient is the interface for the outposts operations
// that the OutpostsSite lister and resource use. It exists so the List and Remove paths
// can be exercised with a mock.
type OutpostsSiteClient interface {
	ListSites(ctx context.Context,
		params *outposts.ListSitesInput, optFns ...func(*outposts.Options),
	) (*outposts.ListSitesOutput, error)
	DeleteSite(ctx context.Context,
		params *outposts.DeleteSiteInput, optFns ...func(*outposts.Options),
	) (*outposts.DeleteSiteOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     OutpostsSiteResource,
		Scope:    nuke.Account,
		Resource: &OutpostsSite{},
		Lister:   &OutpostsSiteLister{},
	})
}

type OutpostsSiteLister struct {
	mockSvc OutpostsSiteClient
}

func (l *OutpostsSiteLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc OutpostsSiteClient
	if l.mockSvc != nil {
		svc = l.mockSvc
	} else {
		svc = outposts.NewFromConfig(*opts.Config)
	}

	var resources []resource.Resource

	paginator := outposts.NewListSitesPaginator(svc, &outposts.ListSitesInput{
		MaxResults: aws.Int32(100),
	})

	for paginator.HasMorePages() {
		resp, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for i := range resp.Sites {
			item := &resp.Sites[i]
			if item.AccountId != nil && opts.AccountID != nil && *item.AccountId != *opts.AccountID {
				continue
			}

			newResource := &OutpostsSite{
				svc:         svc,
				ID:          item.SiteId,
				Name:        item.Name,
				ARN:         item.SiteArn,
				AccountID:   item.AccountId,
				Description: item.Description,
				Tags:        item.Tags,
			}

			resources = append(resources, newResource)
		}
	}

	return resources, nil
}

type OutpostsSite struct {
	svc         OutpostsSiteClient
	ID          *string
	Name        *string
	ARN         *string
	AccountID   *string
	Description *string
	Tags        map[string]string
}

func (r *OutpostsSite) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteSite(ctx, &outposts.DeleteSiteInput{
		SiteId: r.ID,
	})
	return err
}

// DependsOn returns the resource types that must be removed before this one.
func (r *OutpostsSite) DependsOn() []string {
	return []string{
		OutpostsOutpostResource,
	}
}

func (r *OutpostsSite) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *OutpostsSite) String() string {
	return ptr.ToString(r.Name)
}
