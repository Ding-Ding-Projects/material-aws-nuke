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

const IoTFleetWiseCampaignResource = "IoTFleetWiseCampaign"

// IoTFleetWiseCampaignClient is the interface for the iotfleetwise operations used by the
// IoTFleetWiseCampaign lister and resource. It exists so the List and Remove paths can be
// exercised with a mock.
type IoTFleetWiseCampaignClient interface {
	ListCampaigns(ctx context.Context, params *iotfleetwise.ListCampaignsInput,
		optFns ...func(*iotfleetwise.Options)) (*iotfleetwise.ListCampaignsOutput, error)
	DeleteCampaign(ctx context.Context, params *iotfleetwise.DeleteCampaignInput,
		optFns ...func(*iotfleetwise.Options)) (*iotfleetwise.DeleteCampaignOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     IoTFleetWiseCampaignResource,
		Scope:    nuke.Account,
		Resource: &IoTFleetWiseCampaign{},
		Lister:   &IoTFleetWiseCampaignLister{},
	})
}

type IoTFleetWiseCampaignLister struct {
	mockSvc IoTFleetWiseCampaignClient
}

func (l *IoTFleetWiseCampaignLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc IoTFleetWiseCampaignClient
	if l.mockSvc != nil {
		svc = l.mockSvc
	} else {
		svc = iotfleetwise.NewFromConfig(*opts.Config)
	}

	var resources []resource.Resource

	params := &iotfleetwise.ListCampaignsInput{}

	paginator := iotfleetwise.NewListCampaignsPaginator(svc, params)

	for paginator.HasMorePages() {
		resp, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for i := range resp.CampaignSummaries {
			item := &resp.CampaignSummaries[i]
			resources = append(resources, &IoTFleetWiseCampaign{
				svc:              svc,
				Name:             item.Name,
				ARN:              item.Arn,
				Status:           string(item.Status),
				TargetARN:        item.TargetArn,
				SignalCatalogARN: item.SignalCatalogArn,
				CreatedAt:        item.CreationTime,
			})
		}
	}

	return resources, nil
}

type IoTFleetWiseCampaign struct {
	svc              IoTFleetWiseCampaignClient
	Name             *string
	ARN              *string
	Status           string
	TargetARN        *string
	SignalCatalogARN *string
	CreatedAt        *time.Time
}

func (r *IoTFleetWiseCampaign) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteCampaign(ctx, &iotfleetwise.DeleteCampaignInput{
		Name: r.Name,
	})
	return err
}

func (r *IoTFleetWiseCampaign) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *IoTFleetWiseCampaign) String() string {
	return *r.Name
}
