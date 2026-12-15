package resources

import (
	"context"
	"time"

	"github.com/aws/aws-sdk-go-v2/service/iotfleetwise"

	"github.com/ekristen/libnuke/pkg/registry"
	"github.com/ekristen/libnuke/pkg/resource"
	"github.com/ekristen/libnuke/pkg/types"

	"github.com/ekristen/aws-nuke/v3/pkg/nuke"
)

const IoTFleetWiseFleetResource = "IoTFleetWiseFleet"

// IoTFleetWiseFleetClient is the interface for the iotfleetwise operations used by the
// IoTFleetWiseFleet lister and resource. It exists so the List and Remove paths can be
// exercised with a mock.
type IoTFleetWiseFleetClient interface {
	ListFleets(ctx context.Context, params *iotfleetwise.ListFleetsInput,
		optFns ...func(*iotfleetwise.Options)) (*iotfleetwise.ListFleetsOutput, error)
	DeleteFleet(ctx context.Context, params *iotfleetwise.DeleteFleetInput,
		optFns ...func(*iotfleetwise.Options)) (*iotfleetwise.DeleteFleetOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     IoTFleetWiseFleetResource,
		Scope:    nuke.Account,
		Resource: &IoTFleetWiseFleet{},
		Lister:   &IoTFleetWiseFleetLister{},
		DependsOn: []string{
			IoTFleetWiseCampaignResource,
			IoTFleetWiseVehicleResource,
		},
	})
}

type IoTFleetWiseFleetLister struct {
	mockSvc IoTFleetWiseFleetClient
}

func (l *IoTFleetWiseFleetLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc IoTFleetWiseFleetClient
	if l.mockSvc != nil {
		svc = l.mockSvc
	} else {
		svc = iotfleetwise.NewFromConfig(*opts.Config)
	}

	var resources []resource.Resource

	params := &iotfleetwise.ListFleetsInput{}

	paginator := iotfleetwise.NewListFleetsPaginator(svc, params)

	for paginator.HasMorePages() {
		resp, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for i := range resp.FleetSummaries {
			item := &resp.FleetSummaries[i]
			resources = append(resources, &IoTFleetWiseFleet{
				svc:              svc,
				ID:               item.Id,
				ARN:              item.Arn,
				SignalCatalogARN: item.SignalCatalogArn,
				Description:      item.Description,
				CreatedAt:        item.CreationTime,
			})
		}
	}

	return resources, nil
}

type IoTFleetWiseFleet struct {
	svc              IoTFleetWiseFleetClient
	ID               *string
	ARN              *string
	SignalCatalogARN *string
	Description      *string
	CreatedAt        *time.Time
}

func (r *IoTFleetWiseFleet) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteFleet(ctx, &iotfleetwise.DeleteFleetInput{
		FleetId: r.ID,
	})
	return err
}

func (r *IoTFleetWiseFleet) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *IoTFleetWiseFleet) String() string {
	return *r.ID
}
