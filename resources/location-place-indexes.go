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

const LocationPlaceIndexResource = "LocationPlaceIndex"

// LocationPlaceIndexClient is the interface for the location operations used by the
// LocationPlaceIndex lister and resource. It exists so the List and Remove paths can be
// exercised with a mock.
type LocationPlaceIndexClient interface {
	ListPlaceIndexes(ctx context.Context, params *location.ListPlaceIndexesInput,
		optFns ...func(*location.Options)) (*location.ListPlaceIndexesOutput, error)
	DeletePlaceIndex(ctx context.Context, params *location.DeletePlaceIndexInput,
		optFns ...func(*location.Options)) (*location.DeletePlaceIndexOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     LocationPlaceIndexResource,
		Scope:    nuke.Account,
		Resource: &LocationPlaceIndex{},
		Lister:   &LocationPlaceIndexLister{},
	})
}

type LocationPlaceIndexLister struct {
	mockSvc LocationPlaceIndexClient
}

func (l *LocationPlaceIndexLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc LocationPlaceIndexClient
	if l.mockSvc != nil {
		svc = l.mockSvc
	} else {
		svc = location.NewFromConfig(*opts.Config)
	}

	var resources []resource.Resource

	params := &location.ListPlaceIndexesInput{}

	paginator := location.NewListPlaceIndexesPaginator(svc, params)

	for paginator.HasMorePages() {
		resp, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for i := range resp.Entries {
			item := &resp.Entries[i]
			resources = append(resources, &LocationPlaceIndex{
				svc:         svc,
				Name:        item.IndexName,
				DataSource:  item.DataSource,
				Description: item.Description,
				CreatedAt:   item.CreateTime,
				UpdatedAt:   item.UpdateTime,
			})
		}
	}

	return resources, nil
}

type LocationPlaceIndex struct {
	svc         LocationPlaceIndexClient
	Name        *string
	DataSource  *string
	Description *string
	CreatedAt   *time.Time
	UpdatedAt   *time.Time
}

func (r *LocationPlaceIndex) Remove(ctx context.Context) error {
	_, err := r.svc.DeletePlaceIndex(ctx, &location.DeletePlaceIndexInput{
		IndexName: r.Name,
	})
	return err
}

func (r *LocationPlaceIndex) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *LocationPlaceIndex) String() string {
	return *r.Name
}
