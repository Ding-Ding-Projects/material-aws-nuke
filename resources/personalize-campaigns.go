package resources

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/gotidy/ptr"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/personalize"

	"github.com/ekristen/libnuke/pkg/registry"
	"github.com/ekristen/libnuke/pkg/resource"
	"github.com/ekristen/libnuke/pkg/types"

	"github.com/ekristen/aws-nuke/v3/pkg/nuke"
)

const PersonalizeCampaignResource = "PersonalizeCampaign"

// PersonalizeCampaignClient is the interface for the personalize operations
// that the PersonalizeCampaign lister and resource use. It exists so the List and Remove paths
// can be exercised with a mock.
type PersonalizeCampaignClient interface {
	ListCampaigns(ctx context.Context,
		params *personalize.ListCampaignsInput, optFns ...func(*personalize.Options),
	) (*personalize.ListCampaignsOutput, error)
	ListTagsForResource(ctx context.Context,
		params *personalize.ListTagsForResourceInput, optFns ...func(*personalize.Options),
	) (*personalize.ListTagsForResourceOutput, error)
	DeleteCampaign(ctx context.Context,
		params *personalize.DeleteCampaignInput, optFns ...func(*personalize.Options),
	) (*personalize.DeleteCampaignOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     PersonalizeCampaignResource,
		Scope:    nuke.Account,
		Resource: &PersonalizeCampaign{},
		Lister:   &PersonalizeCampaignLister{},
	})
}

type PersonalizeCampaignLister struct {
	mockSvc PersonalizeCampaignClient
}

func (l *PersonalizeCampaignLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc PersonalizeCampaignClient
	if l.mockSvc != nil {
		svc = l.mockSvc
	} else {
		svc = personalize.NewFromConfig(*opts.Config)
	}

	var resources []resource.Resource

	paginator := personalize.NewListCampaignsPaginator(svc, &personalize.ListCampaignsInput{
		MaxResults: aws.Int32(100),
	})

	for paginator.HasMorePages() {
		resp, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for i := range resp.Campaigns {
			item := &resp.Campaigns[i]
			newResource := &PersonalizeCampaign{
				svc:           svc,
				Name:          item.Name,
				ARN:           item.CampaignArn,
				Status:        item.Status,
				CreatedAt:     item.CreationDateTime,
				LastUpdatedAt: item.LastUpdatedDateTime,
			}

			if newResource.ARN != nil {
				tagsResp, err := svc.ListTagsForResource(ctx, &personalize.ListTagsForResourceInput{
					ResourceArn: newResource.ARN,
				})
				if err != nil {
					opts.Logger.WithError(err).Warnf("unable to fetch tags for PersonalizeCampaign: %s", *newResource.ARN)
				} else {
					newResource.Tags = make(map[string]string)
					for _, tag := range tagsResp.Tags {
						newResource.Tags[ptr.ToString(tag.TagKey)] = ptr.ToString(tag.TagValue)
					}
				}
			}

			resources = append(resources, newResource)
		}
	}

	return resources, nil
}

type PersonalizeCampaign struct {
	svc           PersonalizeCampaignClient
	Name          *string
	ARN           *string
	Status        *string
	CreatedAt     *time.Time
	LastUpdatedAt *time.Time
	Tags          map[string]string
}

func (r *PersonalizeCampaign) Filter() error {
	if strings.HasPrefix(ptr.ToString(r.Status), "DELETE") {
		return fmt.Errorf("resource is already being deleted")
	}

	return nil
}

func (r *PersonalizeCampaign) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteCampaign(ctx, &personalize.DeleteCampaignInput{
		CampaignArn: r.ARN,
	})
	return err
}

func (r *PersonalizeCampaign) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *PersonalizeCampaign) String() string {
	return ptr.ToString(r.Name)
}
