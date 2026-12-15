package resources

import (
	"context"

	"github.com/aws/aws-sdk-go-v2/service/lookoutequipment"
	lookoutequipmenttypes "github.com/aws/aws-sdk-go-v2/service/lookoutequipment/types"

	"github.com/ekristen/libnuke/pkg/registry"
	"github.com/ekristen/libnuke/pkg/resource"
	"github.com/ekristen/libnuke/pkg/types"

	"github.com/ekristen/aws-nuke/v3/pkg/nuke"
)

const LookoutEquipmentRetrainingSchedulerResource = "LookoutEquipmentRetrainingScheduler"

// LookoutEquipmentRetrainingSchedulerClient is the interface for the lookoutequipment operations used by the
// LookoutEquipmentRetrainingScheduler lister and resource. It exists so the List and Remove paths can be
// exercised with a mock.
type LookoutEquipmentRetrainingSchedulerClient interface {
	ListRetrainingSchedulers(ctx context.Context, params *lookoutequipment.ListRetrainingSchedulersInput,
		optFns ...func(*lookoutequipment.Options)) (*lookoutequipment.ListRetrainingSchedulersOutput, error)
	StopRetrainingScheduler(ctx context.Context, params *lookoutequipment.StopRetrainingSchedulerInput,
		optFns ...func(*lookoutequipment.Options)) (*lookoutequipment.StopRetrainingSchedulerOutput, error)
	DeleteRetrainingScheduler(ctx context.Context, params *lookoutequipment.DeleteRetrainingSchedulerInput,
		optFns ...func(*lookoutequipment.Options)) (*lookoutequipment.DeleteRetrainingSchedulerOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     LookoutEquipmentRetrainingSchedulerResource,
		Scope:    nuke.Account,
		Resource: &LookoutEquipmentRetrainingScheduler{},
		Lister:   &LookoutEquipmentRetrainingSchedulerLister{},
	})
}

type LookoutEquipmentRetrainingSchedulerLister struct {
	mockSvc LookoutEquipmentRetrainingSchedulerClient
}

func (l *LookoutEquipmentRetrainingSchedulerLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc LookoutEquipmentRetrainingSchedulerClient
	if l.mockSvc != nil {
		svc = l.mockSvc
	} else {
		svc = lookoutequipment.NewFromConfig(*opts.Config)
	}

	var resources []resource.Resource

	params := &lookoutequipment.ListRetrainingSchedulersInput{}

	paginator := lookoutequipment.NewListRetrainingSchedulersPaginator(svc, params)

	for paginator.HasMorePages() {
		resp, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for i := range resp.RetrainingSchedulerSummaries {
			item := &resp.RetrainingSchedulerSummaries[i]
			resources = append(resources, &LookoutEquipmentRetrainingScheduler{
				svc:                 svc,
				ModelName:           item.ModelName,
				ModelARN:            item.ModelArn,
				Status:              string(item.Status),
				RetrainingFrequency: item.RetrainingFrequency,
				LookbackWindow:      item.LookbackWindow,
			})
		}
	}

	return resources, nil
}

type LookoutEquipmentRetrainingScheduler struct {
	svc                 LookoutEquipmentRetrainingSchedulerClient
	ModelName           *string
	ModelARN            *string
	Status              string
	RetrainingFrequency *string
	LookbackWindow      *string
}

func (r *LookoutEquipmentRetrainingScheduler) Remove(ctx context.Context) error {
	// A running retraining scheduler must be stopped before it can be deleted. Stopping is
	// asynchronous, so the delete may fail on the first attempt and succeed on a later retry.
	if r.Status == string(lookoutequipmenttypes.RetrainingSchedulerStatusRunning) {
		if _, err := r.svc.StopRetrainingScheduler(ctx, &lookoutequipment.StopRetrainingSchedulerInput{
			ModelName: r.ModelName,
		}); err != nil {
			return err
		}
		r.Status = string(lookoutequipmenttypes.RetrainingSchedulerStatusStopping)
	}

	_, err := r.svc.DeleteRetrainingScheduler(ctx, &lookoutequipment.DeleteRetrainingSchedulerInput{
		ModelName: r.ModelName,
	})
	return err
}

func (r *LookoutEquipmentRetrainingScheduler) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *LookoutEquipmentRetrainingScheduler) String() string {
	return *r.ModelName
}
