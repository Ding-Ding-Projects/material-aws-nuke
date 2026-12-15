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

const LocationRouteCalculatorResource = "LocationRouteCalculator"

// LocationRouteCalculatorClient is the interface for the location operations used by the
// LocationRouteCalculator lister and resource. It exists so the List and Remove paths can be
// exercised with a mock.
type LocationRouteCalculatorClient interface {
	ListRouteCalculators(ctx context.Context, params *location.ListRouteCalculatorsInput,
		optFns ...func(*location.Options)) (*location.ListRouteCalculatorsOutput, error)
	DeleteRouteCalculator(ctx context.Context, params *location.DeleteRouteCalculatorInput,
		optFns ...func(*location.Options)) (*location.DeleteRouteCalculatorOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     LocationRouteCalculatorResource,
		Scope:    nuke.Account,
		Resource: &LocationRouteCalculator{},
		Lister:   &LocationRouteCalculatorLister{},
	})
}

type LocationRouteCalculatorLister struct {
	mockSvc LocationRouteCalculatorClient
}

func (l *LocationRouteCalculatorLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc LocationRouteCalculatorClient
	if l.mockSvc != nil {
		svc = l.mockSvc
	} else {
		svc = location.NewFromConfig(*opts.Config)
	}

	var resources []resource.Resource

	params := &location.ListRouteCalculatorsInput{}

	paginator := location.NewListRouteCalculatorsPaginator(svc, params)

	for paginator.HasMorePages() {
		resp, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for i := range resp.Entries {
			item := &resp.Entries[i]
			resources = append(resources, &LocationRouteCalculator{
				svc:         svc,
				Name:        item.CalculatorName,
				DataSource:  item.DataSource,
				Description: item.Description,
				CreatedAt:   item.CreateTime,
				UpdatedAt:   item.UpdateTime,
			})
		}
	}

	return resources, nil
}

type LocationRouteCalculator struct {
	svc         LocationRouteCalculatorClient
	Name        *string
	DataSource  *string
	Description *string
	CreatedAt   *time.Time
	UpdatedAt   *time.Time
}

func (r *LocationRouteCalculator) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteRouteCalculator(ctx, &location.DeleteRouteCalculatorInput{
		CalculatorName: r.Name,
	})
	return err
}

func (r *LocationRouteCalculator) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *LocationRouteCalculator) String() string {
	return *r.Name
}
