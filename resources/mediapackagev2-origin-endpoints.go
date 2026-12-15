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

const MediaPackageV2OriginEndpointResource = "MediaPackageV2OriginEndpoint"

// MediaPackageV2OriginEndpointClient is the interface for the mediapackagev2 operations that the
// MediaPackageV2OriginEndpoint lister and resource use. It exists so the List and Remove paths can be
// exercised with a mock.
type MediaPackageV2OriginEndpointClient interface {
	ListChannelGroups(ctx context.Context, params *mediapackagev2.ListChannelGroupsInput,
		optFns ...func(*mediapackagev2.Options)) (*mediapackagev2.ListChannelGroupsOutput, error)
	ListChannels(ctx context.Context, params *mediapackagev2.ListChannelsInput,
		optFns ...func(*mediapackagev2.Options)) (*mediapackagev2.ListChannelsOutput, error)
	ListOriginEndpoints(ctx context.Context, params *mediapackagev2.ListOriginEndpointsInput,
		optFns ...func(*mediapackagev2.Options)) (*mediapackagev2.ListOriginEndpointsOutput, error)
	ListTagsForResource(ctx context.Context, params *mediapackagev2.ListTagsForResourceInput,
		optFns ...func(*mediapackagev2.Options)) (*mediapackagev2.ListTagsForResourceOutput, error)
	DeleteOriginEndpoint(ctx context.Context, params *mediapackagev2.DeleteOriginEndpointInput,
		optFns ...func(*mediapackagev2.Options)) (*mediapackagev2.DeleteOriginEndpointOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     MediaPackageV2OriginEndpointResource,
		Scope:    nuke.Account,
		Resource: &MediaPackageV2OriginEndpoint{},
		Lister:   &MediaPackageV2OriginEndpointLister{},
	})
}

type MediaPackageV2OriginEndpointLister struct {
	mockSvc MediaPackageV2OriginEndpointClient
}

// List walks every channel group and channel and returns their origin endpoints. Origin endpoints
// must be deleted before their channel can be deleted.
func (l *MediaPackageV2OriginEndpointLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc MediaPackageV2OriginEndpointClient
	if l.mockSvc != nil {
		svc = l.mockSvc
	} else {
		svc = mediapackagev2.NewFromConfig(*opts.Config)
	}

	var resources []resource.Resource

	groups := mediapackagev2.NewListChannelGroupsPaginator(svc, &mediapackagev2.ListChannelGroupsInput{
		MaxResults: aws.Int32(100),
	})

	for groups.HasMorePages() {
		groupResp, err := groups.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for g := range groupResp.Items {
			channels := mediapackagev2.NewListChannelsPaginator(svc, &mediapackagev2.ListChannelsInput{
				ChannelGroupName: groupResp.Items[g].ChannelGroupName,
				MaxResults:       aws.Int32(100),
			})

			for channels.HasMorePages() {
				channelResp, err := channels.NextPage(ctx)
				if err != nil {
					return nil, err
				}

				for c := range channelResp.Items {
					endpoints, err := l.listEndpoints(ctx, opts, svc,
						groupResp.Items[g].ChannelGroupName, channelResp.Items[c].ChannelName)
					if err != nil {
						return nil, err
					}
					resources = append(resources, endpoints...)
				}
			}
		}
	}

	return resources, nil
}

func (l *MediaPackageV2OriginEndpointLister) listEndpoints(ctx context.Context, opts *nuke.ListerOpts,
	svc MediaPackageV2OriginEndpointClient, groupName, channelName *string) ([]resource.Resource, error) {
	var resources []resource.Resource

	paginator := mediapackagev2.NewListOriginEndpointsPaginator(svc, &mediapackagev2.ListOriginEndpointsInput{
		ChannelGroupName: groupName,
		ChannelName:      channelName,
		MaxResults:       aws.Int32(100),
	})

	for paginator.HasMorePages() {
		resp, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for i := range resp.Items {
			item := &resp.Items[i]
			newResource := &MediaPackageV2OriginEndpoint{
				svc:              svc,
				Name:             item.OriginEndpointName,
				ChannelGroupName: groupName,
				ChannelName:      channelName,
				ARN:              item.Arn,
				ContainerType:    string(item.ContainerType),
				Description:      item.Description,
				CreatedAt:        item.CreatedAt,
				ModifiedAt:       item.ModifiedAt,
			}

			if newResource.ARN != nil {
				tagsResp, err := svc.ListTagsForResource(ctx, &mediapackagev2.ListTagsForResourceInput{
					ResourceArn: newResource.ARN,
				})
				if err != nil {
					opts.Logger.WithError(err).Warnf("unable to fetch tags for MediaPackageV2OriginEndpoint: %s", *newResource.ARN)
				} else {
					newResource.Tags = tagsResp.Tags
				}
			}

			resources = append(resources, newResource)
		}
	}

	return resources, nil
}

type MediaPackageV2OriginEndpoint struct {
	svc              MediaPackageV2OriginEndpointClient
	Name             *string
	ChannelGroupName *string
	ChannelName      *string
	ARN              *string
	ContainerType    string
	Description      *string
	CreatedAt        *time.Time
	ModifiedAt       *time.Time
	Tags             map[string]string
}

func (r *MediaPackageV2OriginEndpoint) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteOriginEndpoint(ctx, &mediapackagev2.DeleteOriginEndpointInput{
		ChannelGroupName:   r.ChannelGroupName,
		ChannelName:        r.ChannelName,
		OriginEndpointName: r.Name,
	})
	return err
}

func (r *MediaPackageV2OriginEndpoint) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *MediaPackageV2OriginEndpoint) String() string {
	return ptr.ToString(r.Name)
}
