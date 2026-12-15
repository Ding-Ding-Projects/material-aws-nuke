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

const MediaPackageV2ChannelResource = "MediaPackageV2Channel"

// MediaPackageV2ChannelClient is the interface for the mediapackagev2 operations
// that the MediaPackageV2Channel lister and resource use. It exists so the List and Remove paths
// can be exercised with a mock.
type MediaPackageV2ChannelClient interface {
	ListChannelGroups(ctx context.Context,
		params *mediapackagev2.ListChannelGroupsInput, optFns ...func(*mediapackagev2.Options),
	) (*mediapackagev2.ListChannelGroupsOutput, error)
	ListChannels(ctx context.Context,
		params *mediapackagev2.ListChannelsInput, optFns ...func(*mediapackagev2.Options),
	) (*mediapackagev2.ListChannelsOutput, error)
	ListTagsForResource(ctx context.Context,
		params *mediapackagev2.ListTagsForResourceInput, optFns ...func(*mediapackagev2.Options),
	) (*mediapackagev2.ListTagsForResourceOutput, error)
	DeleteChannel(ctx context.Context,
		params *mediapackagev2.DeleteChannelInput, optFns ...func(*mediapackagev2.Options),
	) (*mediapackagev2.DeleteChannelOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     MediaPackageV2ChannelResource,
		Scope:    nuke.Account,
		Resource: &MediaPackageV2Channel{},
		Lister:   &MediaPackageV2ChannelLister{},
	})
}

type MediaPackageV2ChannelLister struct {
	mockSvc MediaPackageV2ChannelClient
}

func (l *MediaPackageV2ChannelLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc MediaPackageV2ChannelClient
	if l.mockSvc != nil {
		svc = l.mockSvc
	} else {
		svc = mediapackagev2.NewFromConfig(*opts.Config)
	}

	var resources []resource.Resource

	parents := mediapackagev2.NewListChannelGroupsPaginator(svc, &mediapackagev2.ListChannelGroupsInput{
		MaxResults: aws.Int32(100),
	})

	for parents.HasMorePages() {
		parentResp, err := parents.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for p := range parentResp.Items {
			parent := &parentResp.Items[p]

			paginator := mediapackagev2.NewListChannelsPaginator(svc, &mediapackagev2.ListChannelsInput{
				ChannelGroupName: parent.ChannelGroupName,
				MaxResults:       aws.Int32(100),
			})

			for paginator.HasMorePages() {
				resp, err := paginator.NextPage(ctx)
				if err != nil {
					return nil, err
				}

				for i := range resp.Items {
					item := &resp.Items[i]
					newResource := &MediaPackageV2Channel{
						svc:              svc,
						Name:             item.ChannelName,
						ChannelGroupName: parent.ChannelGroupName,
						ARN:              item.Arn,
						Description:      item.Description,
						InputType:        string(item.InputType),
						CreatedAt:        item.CreatedAt,
						ModifiedAt:       item.ModifiedAt,
					}

					if newResource.ARN != nil {
						tagsResp, err := svc.ListTagsForResource(ctx, &mediapackagev2.ListTagsForResourceInput{
							ResourceArn: newResource.ARN,
						})
						if err != nil {
							opts.Logger.WithError(err).Warnf("unable to fetch tags for MediaPackageV2Channel: %s", *newResource.ARN)
						} else {
							newResource.Tags = tagsResp.Tags
						}
					}

					resources = append(resources, newResource)
				}
			}
		}
	}

	return resources, nil
}

type MediaPackageV2Channel struct {
	svc              MediaPackageV2ChannelClient
	Name             *string
	ChannelGroupName *string
	ARN              *string
	Description      *string
	InputType        string
	CreatedAt        *time.Time
	ModifiedAt       *time.Time
	Tags             map[string]string
}

func (r *MediaPackageV2Channel) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteChannel(ctx, &mediapackagev2.DeleteChannelInput{
		ChannelGroupName: r.ChannelGroupName,
		ChannelName:      r.Name,
	})
	return err
}

// DependsOn returns the resource types that must be removed before this one.
func (r *MediaPackageV2Channel) DependsOn() []string {
	return []string{
		MediaPackageV2OriginEndpointResource,
	}
}

func (r *MediaPackageV2Channel) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *MediaPackageV2Channel) String() string {
	return ptr.ToString(r.Name)
}
