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

const IoTFleetWiseSignalCatalogResource = "IoTFleetWiseSignalCatalog"

// IoTFleetWiseSignalCatalogClient is the interface for the iotfleetwise operations used by the
// IoTFleetWiseSignalCatalog lister and resource. It exists so the List and Remove paths can be
// exercised with a mock.
type IoTFleetWiseSignalCatalogClient interface {
	ListSignalCatalogs(ctx context.Context, params *iotfleetwise.ListSignalCatalogsInput,
		optFns ...func(*iotfleetwise.Options)) (*iotfleetwise.ListSignalCatalogsOutput, error)
	DeleteSignalCatalog(ctx context.Context, params *iotfleetwise.DeleteSignalCatalogInput,
		optFns ...func(*iotfleetwise.Options)) (*iotfleetwise.DeleteSignalCatalogOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     IoTFleetWiseSignalCatalogResource,
		Scope:    nuke.Account,
		Resource: &IoTFleetWiseSignalCatalog{},
		Lister:   &IoTFleetWiseSignalCatalogLister{},
		DependsOn: []string{
			IoTFleetWiseCampaignResource,
			IoTFleetWiseFleetResource,
			IoTFleetWiseModelManifestResource,
			IoTFleetWiseStateTemplateResource,
		},
	})
}

type IoTFleetWiseSignalCatalogLister struct {
	mockSvc IoTFleetWiseSignalCatalogClient
}

func (l *IoTFleetWiseSignalCatalogLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc IoTFleetWiseSignalCatalogClient
	if l.mockSvc != nil {
		svc = l.mockSvc
	} else {
		svc = iotfleetwise.NewFromConfig(*opts.Config)
	}

	var resources []resource.Resource

	params := &iotfleetwise.ListSignalCatalogsInput{}

	paginator := iotfleetwise.NewListSignalCatalogsPaginator(svc, params)

	for paginator.HasMorePages() {
		resp, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for i := range resp.Summaries {
			item := &resp.Summaries[i]
			resources = append(resources, &IoTFleetWiseSignalCatalog{
				svc:       svc,
				Name:      item.Name,
				ARN:       item.Arn,
				CreatedAt: item.CreationTime,
			})
		}
	}

	return resources, nil
}

type IoTFleetWiseSignalCatalog struct {
	svc       IoTFleetWiseSignalCatalogClient
	Name      *string
	ARN       *string
	CreatedAt *time.Time
}

func (r *IoTFleetWiseSignalCatalog) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteSignalCatalog(ctx, &iotfleetwise.DeleteSignalCatalogInput{
		Name: r.Name,
	})
	return err
}

func (r *IoTFleetWiseSignalCatalog) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *IoTFleetWiseSignalCatalog) String() string {
	return *r.Name
}
