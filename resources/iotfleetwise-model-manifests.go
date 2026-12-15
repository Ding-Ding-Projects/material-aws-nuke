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

const IoTFleetWiseModelManifestResource = "IoTFleetWiseModelManifest"

// IoTFleetWiseModelManifestClient is the interface for the iotfleetwise operations used by the
// IoTFleetWiseModelManifest lister and resource. It exists so the List and Remove paths can be
// exercised with a mock.
type IoTFleetWiseModelManifestClient interface {
	ListModelManifests(ctx context.Context, params *iotfleetwise.ListModelManifestsInput,
		optFns ...func(*iotfleetwise.Options)) (*iotfleetwise.ListModelManifestsOutput, error)
	DeleteModelManifest(ctx context.Context, params *iotfleetwise.DeleteModelManifestInput,
		optFns ...func(*iotfleetwise.Options)) (*iotfleetwise.DeleteModelManifestOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     IoTFleetWiseModelManifestResource,
		Scope:    nuke.Account,
		Resource: &IoTFleetWiseModelManifest{},
		Lister:   &IoTFleetWiseModelManifestLister{},
		DependsOn: []string{
			IoTFleetWiseCampaignResource,
			IoTFleetWiseVehicleResource,
			IoTFleetWiseDecoderManifestResource,
		},
	})
}

type IoTFleetWiseModelManifestLister struct {
	mockSvc IoTFleetWiseModelManifestClient
}

func (l *IoTFleetWiseModelManifestLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc IoTFleetWiseModelManifestClient
	if l.mockSvc != nil {
		svc = l.mockSvc
	} else {
		svc = iotfleetwise.NewFromConfig(*opts.Config)
	}

	var resources []resource.Resource

	params := &iotfleetwise.ListModelManifestsInput{}

	paginator := iotfleetwise.NewListModelManifestsPaginator(svc, params)

	for paginator.HasMorePages() {
		resp, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for i := range resp.Summaries {
			item := &resp.Summaries[i]
			resources = append(resources, &IoTFleetWiseModelManifest{
				svc:              svc,
				Name:             item.Name,
				ARN:              item.Arn,
				Status:           string(item.Status),
				SignalCatalogARN: item.SignalCatalogArn,
				CreatedAt:        item.CreationTime,
			})
		}
	}

	return resources, nil
}

type IoTFleetWiseModelManifest struct {
	svc              IoTFleetWiseModelManifestClient
	Name             *string
	ARN              *string
	Status           string
	SignalCatalogARN *string
	CreatedAt        *time.Time
}

func (r *IoTFleetWiseModelManifest) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteModelManifest(ctx, &iotfleetwise.DeleteModelManifestInput{
		Name: r.Name,
	})
	return err
}

func (r *IoTFleetWiseModelManifest) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *IoTFleetWiseModelManifest) String() string {
	return *r.Name
}
