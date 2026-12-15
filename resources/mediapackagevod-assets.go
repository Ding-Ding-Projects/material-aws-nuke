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

const MediaPackageVODAssetResource = "MediaPackageVODAsset"

// MediaPackageVODAssetClient is the interface for the mediapackagevod operations
// that the MediaPackageVODAsset lister and resource use. It exists so the List and Remove paths
// can be exercised with a mock.
type MediaPackageVODAssetClient interface {
	ListAssets(ctx context.Context,
		params *mediapackagevod.ListAssetsInput, optFns ...func(*mediapackagevod.Options),
	) (*mediapackagevod.ListAssetsOutput, error)
	DeleteAsset(ctx context.Context,
		params *mediapackagevod.DeleteAssetInput, optFns ...func(*mediapackagevod.Options),
	) (*mediapackagevod.DeleteAssetOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     MediaPackageVODAssetResource,
		Scope:    nuke.Account,
		Resource: &MediaPackageVODAsset{},
		Lister:   &MediaPackageVODAssetLister{},
	})
}

type MediaPackageVODAssetLister struct {
	mockSvc MediaPackageVODAssetClient
}

func (l *MediaPackageVODAssetLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc MediaPackageVODAssetClient
	if l.mockSvc != nil {
		svc = l.mockSvc
	} else {
		svc = mediapackagevod.NewFromConfig(*opts.Config)
	}

	var resources []resource.Resource

	paginator := mediapackagevod.NewListAssetsPaginator(svc, &mediapackagevod.ListAssetsInput{
		MaxResults: aws.Int32(100),
	})

	for paginator.HasMorePages() {
		resp, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for i := range resp.Assets {
			item := &resp.Assets[i]
			newResource := &MediaPackageVODAsset{
				svc:              svc,
				ID:               item.Id,
				ARN:              item.Arn,
				PackagingGroupID: item.PackagingGroupId,
				ResourceID:       item.ResourceId,
				SourceARN:        item.SourceArn,
				CreatedAt:        item.CreatedAt,
				Tags:             item.Tags,
			}

			resources = append(resources, newResource)
		}
	}

	return resources, nil
}

type MediaPackageVODAsset struct {
	svc              MediaPackageVODAssetClient
	ID               *string
	ARN              *string
	PackagingGroupID *string
	ResourceID       *string
	SourceARN        *string
	CreatedAt        *string
	Tags             map[string]string
}

func (r *MediaPackageVODAsset) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteAsset(ctx, &mediapackagevod.DeleteAssetInput{
		Id: r.ID,
	})
	return err
}

func (r *MediaPackageVODAsset) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *MediaPackageVODAsset) String() string {
	return ptr.ToString(r.ID)
}
