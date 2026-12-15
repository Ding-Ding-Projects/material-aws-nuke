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

const MediaPackageVODPackagingConfigurationResource = "MediaPackageVODPackagingConfiguration"

// MediaPackageVODPackagingConfigurationClient is the interface for the mediapackagevod operations
// that the MediaPackageVODPackagingConfiguration lister and resource use. It exists so the List and Remove paths
// can be exercised with a mock.
type MediaPackageVODPackagingConfigurationClient interface {
	ListPackagingConfigurations(ctx context.Context,
		params *mediapackagevod.ListPackagingConfigurationsInput, optFns ...func(*mediapackagevod.Options),
	) (*mediapackagevod.ListPackagingConfigurationsOutput, error)
	DeletePackagingConfiguration(ctx context.Context,
		params *mediapackagevod.DeletePackagingConfigurationInput, optFns ...func(*mediapackagevod.Options),
	) (*mediapackagevod.DeletePackagingConfigurationOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     MediaPackageVODPackagingConfigurationResource,
		Scope:    nuke.Account,
		Resource: &MediaPackageVODPackagingConfiguration{},
		Lister:   &MediaPackageVODPackagingConfigurationLister{},
	})
}

type MediaPackageVODPackagingConfigurationLister struct {
	mockSvc MediaPackageVODPackagingConfigurationClient
}

func (l *MediaPackageVODPackagingConfigurationLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc MediaPackageVODPackagingConfigurationClient
	if l.mockSvc != nil {
		svc = l.mockSvc
	} else {
		svc = mediapackagevod.NewFromConfig(*opts.Config)
	}

	var resources []resource.Resource

	paginator := mediapackagevod.NewListPackagingConfigurationsPaginator(svc, &mediapackagevod.ListPackagingConfigurationsInput{
		MaxResults: aws.Int32(100),
	})

	for paginator.HasMorePages() {
		resp, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for i := range resp.PackagingConfigurations {
			item := &resp.PackagingConfigurations[i]
			newResource := &MediaPackageVODPackagingConfiguration{
				svc:              svc,
				ID:               item.Id,
				ARN:              item.Arn,
				PackagingGroupID: item.PackagingGroupId,
				CreatedAt:        item.CreatedAt,
				Tags:             item.Tags,
			}

			resources = append(resources, newResource)
		}
	}

	return resources, nil
}

type MediaPackageVODPackagingConfiguration struct {
	svc              MediaPackageVODPackagingConfigurationClient
	ID               *string
	ARN              *string
	PackagingGroupID *string
	CreatedAt        *string
	Tags             map[string]string
}

func (r *MediaPackageVODPackagingConfiguration) Remove(ctx context.Context) error {
	_, err := r.svc.DeletePackagingConfiguration(ctx, &mediapackagevod.DeletePackagingConfigurationInput{
		Id: r.ID,
	})
	return err
}

func (r *MediaPackageVODPackagingConfiguration) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *MediaPackageVODPackagingConfiguration) String() string {
	return ptr.ToString(r.ID)
}
