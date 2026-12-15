package resources

import (
	"context"
	"time"

	"github.com/aws/aws-sdk-go-v2/service/location"

	"github.com/ekristen/libnuke/pkg/registry"
	"github.com/ekristen/libnuke/pkg/resource"
	"github.com/ekristen/libnuke/pkg/types"

	"github.com/ekristen/aws-nuke/v3/pkg/nuke"
)

const LocationGeofenceCollectionResource = "LocationGeofenceCollection"

// LocationGeofenceCollectionClient is the interface for the location operations used by the
// LocationGeofenceCollection lister and resource. It exists so the List and Remove paths can be
// exercised with a mock.
type LocationGeofenceCollectionClient interface {
	ListGeofenceCollections(ctx context.Context, params *location.ListGeofenceCollectionsInput,
		optFns ...func(*location.Options)) (*location.ListGeofenceCollectionsOutput, error)
	DeleteGeofenceCollection(ctx context.Context, params *location.DeleteGeofenceCollectionInput,
		optFns ...func(*location.Options)) (*location.DeleteGeofenceCollectionOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     LocationGeofenceCollectionResource,
		Scope:    nuke.Account,
		Resource: &LocationGeofenceCollection{},
		Lister:   &LocationGeofenceCollectionLister{},
	})
}

type LocationGeofenceCollectionLister struct {
	mockSvc LocationGeofenceCollectionClient
}

func (l *LocationGeofenceCollectionLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc LocationGeofenceCollectionClient
	if l.mockSvc != nil {
		svc = l.mockSvc
	} else {
		svc = location.NewFromConfig(*opts.Config)
	}

	var resources []resource.Resource

	params := &location.ListGeofenceCollectionsInput{}

	paginator := location.NewListGeofenceCollectionsPaginator(svc, params)

	for paginator.HasMorePages() {
		resp, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for i := range resp.Entries {
			item := &resp.Entries[i]
			resources = append(resources, &LocationGeofenceCollection{
				svc:         svc,
				Name:        item.CollectionName,
				Description: item.Description,
				CreatedAt:   item.CreateTime,
				UpdatedAt:   item.UpdateTime,
			})
		}
	}

	return resources, nil
}

type LocationGeofenceCollection struct {
	svc         LocationGeofenceCollectionClient
	Name        *string
	Description *string
	CreatedAt   *time.Time
	UpdatedAt   *time.Time
}

func (r *LocationGeofenceCollection) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteGeofenceCollection(ctx, &location.DeleteGeofenceCollectionInput{
		CollectionName: r.Name,
	})
	return err
}

func (r *LocationGeofenceCollection) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *LocationGeofenceCollection) String() string {
	return *r.Name
}
