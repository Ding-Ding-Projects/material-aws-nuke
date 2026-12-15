package resources

import (
	"context"

	"github.com/gotidy/ptr"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/mediapackagevod"

	"github.com/ekristen/libnuke/pkg/registry"
	"github.com/ekristen/libnuke/pkg/resource"
	"github.com/ekristen/libnuke/pkg/types"

	"github.com/ekristen/aws-nuke/v3/pkg/nuke"
)

const MediaPackageVODPackagingGroupResource = "MediaPackageVODPackagingGroup"

// MediaPackageVODPackagingGroupClient is the interface for the mediapackagevod operations
// that the MediaPackageVODPackagingGroup lister and resource use. It exists so the List and Remove paths
// can be exercised with a mock.
type MediaPackageVODPackagingGroupClient interface {
	ListPackagingGroups(ctx context.Context,
		params *mediapackagevod.ListPackagingGroupsInput, optFns ...func(*mediapackagevod.Options),
	) (*mediapackagevod.ListPackagingGroupsOutput, error)
	DeletePackagingGroup(ctx context.Context,
		params *mediapackagevod.DeletePackagingGroupInput, optFns ...func(*mediapackagevod.Options),
	) (*mediapackagevod.DeletePackagingGroupOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     MediaPackageVODPackagingGroupResource,
		Scope:    nuke.Account,
		Resource: &MediaPackageVODPackagingGroup{},
		Lister:   &MediaPackageVODPackagingGroupLister{},
	})
}

type MediaPackageVODPackagingGroupLister struct {
	mockSvc MediaPackageVODPackagingGroupClient
}

func (l *MediaPackageVODPackagingGroupLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc MediaPackageVODPackagingGroupClient
	if l.mockSvc != nil {
		svc = l.mockSvc
	} else {
		svc = mediapackagevod.NewFromConfig(*opts.Config)
	}

	var resources []resource.Resource

	paginator := mediapackagevod.NewListPackagingGroupsPaginator(svc, &mediapackagevod.ListPackagingGroupsInput{
		MaxResults: aws.Int32(100),
	})

	for paginator.HasMorePages() {
		resp, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for i := range resp.PackagingGroups {
			item := &resp.PackagingGroups[i]
			newResource := &MediaPackageVODPackagingGroup{
				svc:                   svc,
				ID:                    item.Id,
				ARN:                   item.Arn,
				DomainName:            item.DomainName,
				ApproximateAssetCount: item.ApproximateAssetCount,
				CreatedAt:             item.CreatedAt,
				Tags:                  item.Tags,
			}

			resources = append(resources, newResource)
		}
	}

	return resources, nil
}

type MediaPackageVODPackagingGroup struct {
	svc                   MediaPackageVODPackagingGroupClient
	ID                    *string
	ARN                   *string
	DomainName            *string
	ApproximateAssetCount *int32
	CreatedAt             *string
	Tags                  map[string]string
}

func (r *MediaPackageVODPackagingGroup) Remove(ctx context.Context) error {
	_, err := r.svc.DeletePackagingGroup(ctx, &mediapackagevod.DeletePackagingGroupInput{
		Id: r.ID,
	})
	return err
}

// DependsOn returns the resource types that must be removed before this one.
func (r *MediaPackageVODPackagingGroup) DependsOn() []string {
	return []string{
		MediaPackageVODAssetResource,
		MediaPackageVODPackagingConfigurationResource,
	}
}

func (r *MediaPackageVODPackagingGroup) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *MediaPackageVODPackagingGroup) String() string {
	return ptr.ToString(r.ID)
}
