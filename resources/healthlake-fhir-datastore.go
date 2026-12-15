package resources

import (
	"context"
	"fmt"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/healthlake"
	healthlaketypes "github.com/aws/aws-sdk-go-v2/service/healthlake/types"

	"github.com/ekristen/libnuke/pkg/registry"
	"github.com/ekristen/libnuke/pkg/resource"
	"github.com/ekristen/libnuke/pkg/types"

	"github.com/ekristen/aws-nuke/v3/pkg/nuke"
)

const HealthLakeFHIRDatastoreResource = "HealthLakeFHIRDatastore"

// HealthLakeFHIRDatastoreClient is the interface for the healthlake operations used by the HealthLake FHIR data
// store lister and resource. It exists so the List and Remove paths can be exercised with a mock.
type HealthLakeFHIRDatastoreClient interface {
	ListFHIRDatastores(ctx context.Context, params *healthlake.ListFHIRDatastoresInput,
		optFns ...func(*healthlake.Options)) (*healthlake.ListFHIRDatastoresOutput, error)
	ListTagsForResource(ctx context.Context, params *healthlake.ListTagsForResourceInput,
		optFns ...func(*healthlake.Options)) (*healthlake.ListTagsForResourceOutput, error)
	DeleteFHIRDatastore(ctx context.Context, params *healthlake.DeleteFHIRDatastoreInput,
		optFns ...func(*healthlake.Options)) (*healthlake.DeleteFHIRDatastoreOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     HealthLakeFHIRDatastoreResource,
		Scope:    nuke.Account,
		Resource: &HealthLakeFHIRDatastore{},
		Lister:   &HealthLakeFHIRDatastoreLister{},
	})
}

type HealthLakeFHIRDatastoreLister struct {
	mockSvc HealthLakeFHIRDatastoreClient
}

func (l *HealthLakeFHIRDatastoreLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc HealthLakeFHIRDatastoreClient
	if l.mockSvc != nil {
		svc = l.mockSvc
	} else {
		svc = healthlake.NewFromConfig(*opts.Config)
	}

	var resources []resource.Resource

	params := &healthlake.ListFHIRDatastoresInput{}
	paginator := healthlake.NewListFHIRDatastoresPaginator(svc, params)

	for paginator.HasMorePages() {
		resp, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for i := range resp.DatastorePropertiesList {
			item := &resp.DatastorePropertiesList[i]
			tags := map[string]string{}
			tagsResp, err := svc.ListTagsForResource(ctx, &healthlake.ListTagsForResourceInput{
				ResourceARN: item.DatastoreArn,
			})
			if err != nil {
				opts.Logger.WithError(err).Warnf("unable to fetch tags for HealthLake FHIR data store: %s",
					aws.ToString(item.DatastoreArn))
			} else {
				for _, tag := range tagsResp.Tags {
					tags[aws.ToString(tag.Key)] = aws.ToString(tag.Value)
				}
			}

			resources = append(resources, &HealthLakeFHIRDatastore{
				svc:         svc,
				ID:          item.DatastoreId,
				ARN:         item.DatastoreArn,
				Name:        item.DatastoreName,
				Status:      string(item.DatastoreStatus),
				TypeVersion: string(item.DatastoreTypeVersion),
				CreatedAt:   item.CreatedAt,
				Tags:        tags,
			})
		}
	}

	return resources, nil
}

// HealthLakeFHIRDatastore represents a HealthLake FHIR data store.
type HealthLakeFHIRDatastore struct {
	svc         HealthLakeFHIRDatastoreClient
	ID          *string
	ARN         *string
	Name        *string
	Status      string
	TypeVersion string
	CreatedAt   *time.Time
	Tags        map[string]string
}

func (r *HealthLakeFHIRDatastore) Filter() error {
	if r.Status == string(healthlaketypes.DatastoreStatusDeleted) {
		return fmt.Errorf("data store already deleted")
	}
	return nil
}

func (r *HealthLakeFHIRDatastore) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteFHIRDatastore(ctx, &healthlake.DeleteFHIRDatastoreInput{
		DatastoreId: r.ID,
	})
	return err
}

func (r *HealthLakeFHIRDatastore) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *HealthLakeFHIRDatastore) String() string {
	return aws.ToString(r.Name)
}
