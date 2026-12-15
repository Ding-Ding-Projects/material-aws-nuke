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

const LocationMapResource = "LocationMap"

// LocationMapClient is the interface for the location operations used by the
// LocationMap lister and resource. It exists so the List and Remove paths can be
// exercised with a mock.
type LocationMapClient interface {
	ListMaps(ctx context.Context, params *location.ListMapsInput,
		optFns ...func(*location.Options)) (*location.ListMapsOutput, error)
	DeleteMap(ctx context.Context, params *location.DeleteMapInput,
		optFns ...func(*location.Options)) (*location.DeleteMapOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     LocationMapResource,
		Scope:    nuke.Account,
		Resource: &LocationMap{},
		Lister:   &LocationMapLister{},
	})
}

type LocationMapLister struct {
	mockSvc LocationMapClient
}

func (l *LocationMapLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc LocationMapClient
	if l.mockSvc != nil {
		svc = l.mockSvc
	} else {
		svc = location.NewFromConfig(*opts.Config)
	}

	var resources []resource.Resource

	params := &location.ListMapsInput{}

	paginator := location.NewListMapsPaginator(svc, params)

	for paginator.HasMorePages() {
		resp, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for i := range resp.Entries {
			item := &resp.Entries[i]
			resources = append(resources, &LocationMap{
				svc:         svc,
				Name:        item.MapName,
				DataSource:  item.DataSource,
				Description: item.Description,
				CreatedAt:   item.CreateTime,
				UpdatedAt:   item.UpdateTime,
			})
		}
	}

	return resources, nil
}

type LocationMap struct {
	svc         LocationMapClient
	Name        *string
	DataSource  *string
	Description *string
	CreatedAt   *time.Time
	UpdatedAt   *time.Time
}

func (r *LocationMap) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteMap(ctx, &location.DeleteMapInput{
		MapName: r.Name,
	})
	return err
}

func (r *LocationMap) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *LocationMap) String() string {
	return *r.Name
}
