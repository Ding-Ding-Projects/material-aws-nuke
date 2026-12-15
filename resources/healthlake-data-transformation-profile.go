package resources

import (
	"context"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/healthlake"
	healthlaketypes "github.com/aws/aws-sdk-go-v2/service/healthlake/types"

	"github.com/ekristen/libnuke/pkg/registry"
	"github.com/ekristen/libnuke/pkg/resource"
	"github.com/ekristen/libnuke/pkg/types"

	"github.com/ekristen/aws-nuke/v3/pkg/nuke"
)

const HealthLakeDataTransformationProfileResource = "HealthLakeDataTransformationProfile"

// HealthLakeDataTransformationProfileClient is the interface for the healthlake operations used by the
// HealthLake data transformation profile lister and resource. It exists so the List and Remove paths can be
// exercised with a mock.
type HealthLakeDataTransformationProfileClient interface {
	ListDataTransformationProfiles(ctx context.Context, params *healthlake.ListDataTransformationProfilesInput,
		optFns ...func(*healthlake.Options)) (*healthlake.ListDataTransformationProfilesOutput, error)
	DeleteDataTransformationProfile(ctx context.Context, params *healthlake.DeleteDataTransformationProfileInput,
		optFns ...func(*healthlake.Options)) (*healthlake.DeleteDataTransformationProfileOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     HealthLakeDataTransformationProfileResource,
		Scope:    nuke.Account,
		Resource: &HealthLakeDataTransformationProfile{},
		Lister:   &HealthLakeDataTransformationProfileLister{},
	})
}

type HealthLakeDataTransformationProfileLister struct {
	mockSvc HealthLakeDataTransformationProfileClient
}

func (l *HealthLakeDataTransformationProfileLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc HealthLakeDataTransformationProfileClient
	if l.mockSvc != nil {
		svc = l.mockSvc
	} else {
		svc = healthlake.NewFromConfig(*opts.Config)
	}

	var resources []resource.Resource

	// Listing profiles requires a source format, so each known format is queried in turn.
	parents := healthlaketypes.SourceFormat("").Values()

	for _, parent := range parents {
		params := &healthlake.ListDataTransformationProfilesInput{
			SourceFormat: parent,
		}
		paginator := healthlake.NewListDataTransformationProfilesPaginator(svc, params)

		for paginator.HasMorePages() {
			resp, err := paginator.NextPage(ctx)
			if err != nil {
				return nil, err
			}

			for i := range resp.Items {
				item := &resp.Items[i]
				resources = append(resources, &HealthLakeDataTransformationProfile{
					svc:           svc,
					ID:            item.ProfileId,
					Name:          item.ProfileName,
					SourceFormat:  string(item.SourceFormat),
					TargetFormat:  string(item.TargetFormat),
					LastUpdatedAt: item.LastUpdatedAt,
				})
			}
		}
	}

	return resources, nil
}

// HealthLakeDataTransformationProfile represents a HealthLake data transformation profile.
type HealthLakeDataTransformationProfile struct {
	svc           HealthLakeDataTransformationProfileClient
	ID            *string
	Name          *string
	SourceFormat  string
	TargetFormat  string
	LastUpdatedAt *time.Time
}

func (r *HealthLakeDataTransformationProfile) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteDataTransformationProfile(ctx, &healthlake.DeleteDataTransformationProfileInput{
		ProfileId: r.ID,
	})
	return err
}

func (r *HealthLakeDataTransformationProfile) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *HealthLakeDataTransformationProfile) String() string {
	return aws.ToString(r.Name)
}
