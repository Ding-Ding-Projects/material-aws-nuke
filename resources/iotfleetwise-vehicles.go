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

const IoTFleetWiseVehicleResource = "IoTFleetWiseVehicle"

// IoTFleetWiseVehicleClient is the interface for the iotfleetwise operations used by the
// IoTFleetWiseVehicle lister and resource. It exists so the List and Remove paths can be
// exercised with a mock.
type IoTFleetWiseVehicleClient interface {
	ListVehicles(ctx context.Context, params *iotfleetwise.ListVehiclesInput,
		optFns ...func(*iotfleetwise.Options)) (*iotfleetwise.ListVehiclesOutput, error)
	DeleteVehicle(ctx context.Context, params *iotfleetwise.DeleteVehicleInput,
		optFns ...func(*iotfleetwise.Options)) (*iotfleetwise.DeleteVehicleOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     IoTFleetWiseVehicleResource,
		Scope:    nuke.Account,
		Resource: &IoTFleetWiseVehicle{},
		Lister:   &IoTFleetWiseVehicleLister{},
		DependsOn: []string{
			IoTFleetWiseCampaignResource,
		},
	})
}

type IoTFleetWiseVehicleLister struct {
	mockSvc IoTFleetWiseVehicleClient
}

func (l *IoTFleetWiseVehicleLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc IoTFleetWiseVehicleClient
	if l.mockSvc != nil {
		svc = l.mockSvc
	} else {
		svc = iotfleetwise.NewFromConfig(*opts.Config)
	}

	var resources []resource.Resource

	params := &iotfleetwise.ListVehiclesInput{}

	paginator := iotfleetwise.NewListVehiclesPaginator(svc, params)

	for paginator.HasMorePages() {
		resp, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for i := range resp.VehicleSummaries {
			item := &resp.VehicleSummaries[i]
			resources = append(resources, &IoTFleetWiseVehicle{
				svc:                svc,
				Name:               item.VehicleName,
				ARN:                item.Arn,
				ModelManifestARN:   item.ModelManifestArn,
				DecoderManifestARN: item.DecoderManifestArn,
				CreatedAt:          item.CreationTime,
			})
		}
	}

	return resources, nil
}

type IoTFleetWiseVehicle struct {
	svc                IoTFleetWiseVehicleClient
	Name               *string
	ARN                *string
	ModelManifestARN   *string
	DecoderManifestARN *string
	CreatedAt          *time.Time
}

func (r *IoTFleetWiseVehicle) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteVehicle(ctx, &iotfleetwise.DeleteVehicleInput{
		VehicleName: r.Name,
	})
	return err
}

func (r *IoTFleetWiseVehicle) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *IoTFleetWiseVehicle) String() string {
	return *r.Name
}
