package resources

import (
	"context"
	"time"

	"github.com/gotidy/ptr"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/mediapackagev2"

	"github.com/ekristen/libnuke/pkg/registry"
	"github.com/ekristen/libnuke/pkg/resource"
	"github.com/ekristen/libnuke/pkg/types"

	"github.com/ekristen/aws-nuke/v3/pkg/nuke"
)

const MediaPackageV2ChannelGroupResource = "MediaPackageV2ChannelGroup"

// MediaPackageV2ChannelGroupClient is the interface for the mediapackagev2 operations
// that the MediaPackageV2ChannelGroup lister and resource use. It exists so the List and Remove paths
// can be exercised with a mock.
type MediaPackageV2ChannelGroupClient interface {
	ListChannelGroups(ctx context.Context,
		params *mediapackagev2.ListChannelGroupsInput, optFns ...func(*mediapackagev2.Options),
	) (*mediapackagev2.ListChannelGroupsOutput, error)
	ListTagsForResource(ctx context.Context,
		params *mediapackagev2.ListTagsForResourceInput, optFns ...func(*mediapackagev2.Options),
	) (*mediapackagev2.ListTagsForResourceOutput, error)
	DeleteChannelGroup(ctx context.Context,
		params *mediapackagev2.DeleteChannelGroupInput, optFns ...func(*mediapackagev2.Options),
	) (*mediapackagev2.DeleteChannelGroupOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     MediaPackageV2ChannelGroupResource,
		Scope:    nuke.Account,
		Resource: &MediaPackageV2ChannelGroup{},
		Lister:   &MediaPackageV2ChannelGroupLister{},
	})
}

type MediaPackageV2ChannelGroupLister struct {
	mockSvc MediaPackageV2ChannelGroupClient
}

func (l *MediaPackageV2ChannelGroupLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc MediaPackageV2ChannelGroupClient
	if l.mockSvc != nil {
		svc = l.mockSvc
	} else {
		svc = mediapackagev2.NewFromConfig(*opts.Config)
	}

	var resources []resource.Resource

	paginator := mediapackagev2.NewListChannelGroupsPaginator(svc, &mediapackagev2.ListChannelGroupsInput{
		MaxResults: aws.Int32(100),
	})

	for paginator.HasMorePages() {
		resp, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for i := range resp.Items {
			item := &resp.Items[i]
			newResource := &MediaPackageV2ChannelGroup{
				svc:         svc,
				Name:        item.ChannelGroupName,
				ARN:         item.Arn,
				Description: item.Description,
				CreatedAt:   item.CreatedAt,
				ModifiedAt:  item.ModifiedAt,
			}

			if newResource.ARN != nil {
				tagsResp, err := svc.ListTagsForResource(ctx, &mediapackagev2.ListTagsForResourceInput{
					ResourceArn: newResource.ARN,
				})
				if err != nil {
					opts.Logger.WithError(err).Warnf("unable to fetch tags for MediaPackageV2ChannelGroup: %s", *newResource.ARN)
				} else {
					newResource.Tags = tagsResp.Tags
				}
			}

			resources = append(resources, newResource)
		}
	}

	return resources, nil
}

type MediaPackageV2ChannelGroup struct {
	svc         MediaPackageV2ChannelGroupClient
	Name        *string
	ARN         *string
	Description *string
	CreatedAt   *time.Time
	ModifiedAt  *time.Time
	Tags        map[string]string
}

func (r *MediaPackageV2ChannelGroup) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteChannelGroup(ctx, &mediapackagev2.DeleteChannelGroupInput{
		ChannelGroupName: r.Name,
	})
	return err
}

// DependsOn returns the resource types that must be removed before this one.
func (r *MediaPackageV2ChannelGroup) DependsOn() []string {
	return []string{
		MediaPackageV2ChannelResource,
	}
}

func (r *MediaPackageV2ChannelGroup) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *MediaPackageV2ChannelGroup) String() string {
	return ptr.ToString(r.Name)
}
