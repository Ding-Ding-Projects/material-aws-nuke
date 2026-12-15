package resources

import (
	"context"
	"time"

	"github.com/aws/aws-sdk-go-v2/service/lookoutequipment"

	"github.com/ekristen/libnuke/pkg/registry"
	"github.com/ekristen/libnuke/pkg/resource"
	"github.com/ekristen/libnuke/pkg/types"

	"github.com/ekristen/aws-nuke/v3/pkg/nuke"
)

const LookoutEquipmentDatasetResource = "LookoutEquipmentDataset"

// LookoutEquipmentDatasetClient is the interface for the lookoutequipment operations used by the
// LookoutEquipmentDataset lister and resource. It exists so the List and Remove paths can be
// exercised with a mock.
type LookoutEquipmentDatasetClient interface {
	ListDatasets(ctx context.Context, params *lookoutequipment.ListDatasetsInput,
		optFns ...func(*lookoutequipment.Options)) (*lookoutequipment.ListDatasetsOutput, error)
	DeleteDataset(ctx context.Context, params *lookoutequipment.DeleteDatasetInput,
		optFns ...func(*lookoutequipment.Options)) (*lookoutequipment.DeleteDatasetOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     LookoutEquipmentDatasetResource,
		Scope:    nuke.Account,
		Resource: &LookoutEquipmentDataset{},
		Lister:   &LookoutEquipmentDatasetLister{},
		DependsOn: []string{
			LookoutEquipmentModelResource,
		},
	})
}

type LookoutEquipmentDatasetLister struct {
	mockSvc LookoutEquipmentDatasetClient
}

func (l *LookoutEquipmentDatasetLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc LookoutEquipmentDatasetClient
	if l.mockSvc != nil {
		svc = l.mockSvc
	} else {
		svc = lookoutequipment.NewFromConfig(*opts.Config)
	}

	var resources []resource.Resource

	params := &lookoutequipment.ListDatasetsInput{}

	paginator := lookoutequipment.NewListDatasetsPaginator(svc, params)

	for paginator.HasMorePages() {
		resp, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for i := range resp.DatasetSummaries {
			item := &resp.DatasetSummaries[i]
			resources = append(resources, &LookoutEquipmentDataset{
				svc:       svc,
				Name:      item.DatasetName,
				ARN:       item.DatasetArn,
				Status:    string(item.Status),
				CreatedAt: item.CreatedAt,
			})
		}
	}

	return resources, nil
}

type LookoutEquipmentDataset struct {
	svc       LookoutEquipmentDatasetClient
	Name      *string
	ARN       *string
	Status    string
	CreatedAt *time.Time
}

func (r *LookoutEquipmentDataset) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteDataset(ctx, &lookoutequipment.DeleteDatasetInput{
		DatasetName: r.Name,
	})
	return err
}

func (r *LookoutEquipmentDataset) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *LookoutEquipmentDataset) String() string {
	return *r.Name
}
