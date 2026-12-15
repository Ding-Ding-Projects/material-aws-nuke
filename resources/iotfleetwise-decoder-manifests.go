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

const IoTFleetWiseDecoderManifestResource = "IoTFleetWiseDecoderManifest"

// IoTFleetWiseDecoderManifestClient is the interface for the iotfleetwise operations used by the
// IoTFleetWiseDecoderManifest lister and resource. It exists so the List and Remove paths can be
// exercised with a mock.
type IoTFleetWiseDecoderManifestClient interface {
	ListDecoderManifests(ctx context.Context, params *iotfleetwise.ListDecoderManifestsInput,
		optFns ...func(*iotfleetwise.Options)) (*iotfleetwise.ListDecoderManifestsOutput, error)
	DeleteDecoderManifest(ctx context.Context, params *iotfleetwise.DeleteDecoderManifestInput,
		optFns ...func(*iotfleetwise.Options)) (*iotfleetwise.DeleteDecoderManifestOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     IoTFleetWiseDecoderManifestResource,
		Scope:    nuke.Account,
		Resource: &IoTFleetWiseDecoderManifest{},
		Lister:   &IoTFleetWiseDecoderManifestLister{},
		DependsOn: []string{
			IoTFleetWiseCampaignResource,
			IoTFleetWiseVehicleResource,
		},
	})
}

type IoTFleetWiseDecoderManifestLister struct {
	mockSvc IoTFleetWiseDecoderManifestClient
}

func (l *IoTFleetWiseDecoderManifestLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc IoTFleetWiseDecoderManifestClient
	if l.mockSvc != nil {
		svc = l.mockSvc
	} else {
		svc = iotfleetwise.NewFromConfig(*opts.Config)
	}

	var resources []resource.Resource

	params := &iotfleetwise.ListDecoderManifestsInput{}

	paginator := iotfleetwise.NewListDecoderManifestsPaginator(svc, params)

	for paginator.HasMorePages() {
		resp, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for i := range resp.Summaries {
			item := &resp.Summaries[i]
			resources = append(resources, &IoTFleetWiseDecoderManifest{
				svc:              svc,
				Name:             item.Name,
				ARN:              item.Arn,
				Status:           string(item.Status),
				ModelManifestARN: item.ModelManifestArn,
				CreatedAt:        item.CreationTime,
			})
		}
	}

	return resources, nil
}

type IoTFleetWiseDecoderManifest struct {
	svc              IoTFleetWiseDecoderManifestClient
	Name             *string
	ARN              *string
	Status           string
	ModelManifestARN *string
	CreatedAt        *time.Time
}

func (r *IoTFleetWiseDecoderManifest) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteDecoderManifest(ctx, &iotfleetwise.DeleteDecoderManifestInput{
		Name: r.Name,
	})
	return err
}

func (r *IoTFleetWiseDecoderManifest) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *IoTFleetWiseDecoderManifest) String() string {
	return *r.Name
}
