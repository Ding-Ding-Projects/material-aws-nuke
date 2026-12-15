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

const LookoutEquipmentModelResource = "LookoutEquipmentModel"

// LookoutEquipmentModelClient is the interface for the lookoutequipment operations used by the
// LookoutEquipmentModel lister and resource. It exists so the List and Remove paths can be
// exercised with a mock.
type LookoutEquipmentModelClient interface {
	ListModels(ctx context.Context, params *lookoutequipment.ListModelsInput,
		optFns ...func(*lookoutequipment.Options)) (*lookoutequipment.ListModelsOutput, error)
	DeleteModel(ctx context.Context, params *lookoutequipment.DeleteModelInput,
		optFns ...func(*lookoutequipment.Options)) (*lookoutequipment.DeleteModelOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     LookoutEquipmentModelResource,
		Scope:    nuke.Account,
		Resource: &LookoutEquipmentModel{},
		Lister:   &LookoutEquipmentModelLister{},
		DependsOn: []string{
			LookoutEquipmentInferenceSchedulerResource,
			LookoutEquipmentRetrainingSchedulerResource,
		},
	})
}

type LookoutEquipmentModelLister struct {
	mockSvc LookoutEquipmentModelClient
}

func (l *LookoutEquipmentModelLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc LookoutEquipmentModelClient
	if l.mockSvc != nil {
		svc = l.mockSvc
	} else {
		svc = lookoutequipment.NewFromConfig(*opts.Config)
	}

	var resources []resource.Resource

	params := &lookoutequipment.ListModelsInput{}

	paginator := lookoutequipment.NewListModelsPaginator(svc, params)

	for paginator.HasMorePages() {
		resp, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for i := range resp.ModelSummaries {
			item := &resp.ModelSummaries[i]
			resources = append(resources, &LookoutEquipmentModel{
				svc:         svc,
				Name:        item.ModelName,
				ARN:         item.ModelArn,
				DatasetName: item.DatasetName,
				Status:      string(item.Status),
				CreatedAt:   item.CreatedAt,
			})
		}
	}

	return resources, nil
}

type LookoutEquipmentModel struct {
	svc         LookoutEquipmentModelClient
	Name        *string
	ARN         *string
	DatasetName *string
	Status      string
	CreatedAt   *time.Time
}

func (r *LookoutEquipmentModel) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteModel(ctx, &lookoutequipment.DeleteModelInput{
		ModelName: r.Name,
	})
	return err
}

func (r *LookoutEquipmentModel) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *LookoutEquipmentModel) String() string {
	return *r.Name
}
