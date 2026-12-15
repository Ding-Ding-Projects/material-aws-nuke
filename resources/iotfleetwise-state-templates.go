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

const IoTFleetWiseStateTemplateResource = "IoTFleetWiseStateTemplate"

// IoTFleetWiseStateTemplateClient is the interface for the iotfleetwise operations used by the
// IoTFleetWiseStateTemplate lister and resource. It exists so the List and Remove paths can be
// exercised with a mock.
type IoTFleetWiseStateTemplateClient interface {
	ListStateTemplates(ctx context.Context, params *iotfleetwise.ListStateTemplatesInput,
		optFns ...func(*iotfleetwise.Options)) (*iotfleetwise.ListStateTemplatesOutput, error)
	DeleteStateTemplate(ctx context.Context, params *iotfleetwise.DeleteStateTemplateInput,
		optFns ...func(*iotfleetwise.Options)) (*iotfleetwise.DeleteStateTemplateOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     IoTFleetWiseStateTemplateResource,
		Scope:    nuke.Account,
		Resource: &IoTFleetWiseStateTemplate{},
		Lister:   &IoTFleetWiseStateTemplateLister{},
		DependsOn: []string{
			IoTFleetWiseCampaignResource,
			IoTFleetWiseVehicleResource,
		},
	})
}

type IoTFleetWiseStateTemplateLister struct {
	mockSvc IoTFleetWiseStateTemplateClient
}

func (l *IoTFleetWiseStateTemplateLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc IoTFleetWiseStateTemplateClient
	if l.mockSvc != nil {
		svc = l.mockSvc
	} else {
		svc = iotfleetwise.NewFromConfig(*opts.Config)
	}

	var resources []resource.Resource

	params := &iotfleetwise.ListStateTemplatesInput{}

	paginator := iotfleetwise.NewListStateTemplatesPaginator(svc, params)

	for paginator.HasMorePages() {
		resp, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for i := range resp.Summaries {
			item := &resp.Summaries[i]
			resources = append(resources, &IoTFleetWiseStateTemplate{
				svc:              svc,
				ID:               item.Id,
				Name:             item.Name,
				ARN:              item.Arn,
				SignalCatalogARN: item.SignalCatalogArn,
				CreatedAt:        item.CreationTime,
			})
		}
	}

	return resources, nil
}

type IoTFleetWiseStateTemplate struct {
	svc              IoTFleetWiseStateTemplateClient
	ID               *string
	Name             *string
	ARN              *string
	SignalCatalogARN *string
	CreatedAt        *time.Time
}

func (r *IoTFleetWiseStateTemplate) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteStateTemplate(ctx, &iotfleetwise.DeleteStateTemplateInput{
		Identifier: r.ID,
	})
	return err
}

func (r *IoTFleetWiseStateTemplate) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *IoTFleetWiseStateTemplate) String() string {
	if r.Name != nil {
		return *r.Name
	}
	return *r.ID
}
