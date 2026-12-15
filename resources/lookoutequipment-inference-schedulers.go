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

const LookoutEquipmentInferenceSchedulerResource = "LookoutEquipmentInferenceScheduler"

// LookoutEquipmentInferenceSchedulerClient is the interface for the lookoutequipment operations used by the
// LookoutEquipmentInferenceScheduler lister and resource. It exists so the List and Remove paths can be
// exercised with a mock.
type LookoutEquipmentInferenceSchedulerClient interface {
	ListInferenceSchedulers(ctx context.Context, params *lookoutequipment.ListInferenceSchedulersInput,
		optFns ...func(*lookoutequipment.Options)) (*lookoutequipment.ListInferenceSchedulersOutput, error)
	StopInferenceScheduler(ctx context.Context, params *lookoutequipment.StopInferenceSchedulerInput,
		optFns ...func(*lookoutequipment.Options)) (*lookoutequipment.StopInferenceSchedulerOutput, error)
	DeleteInferenceScheduler(ctx context.Context, params *lookoutequipment.DeleteInferenceSchedulerInput,
		optFns ...func(*lookoutequipment.Options)) (*lookoutequipment.DeleteInferenceSchedulerOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     LookoutEquipmentInferenceSchedulerResource,
		Scope:    nuke.Account,
		Resource: &LookoutEquipmentInferenceScheduler{},
		Lister:   &LookoutEquipmentInferenceSchedulerLister{},
	})
}

type LookoutEquipmentInferenceSchedulerLister struct {
	mockSvc LookoutEquipmentInferenceSchedulerClient
}

func (l *LookoutEquipmentInferenceSchedulerLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc LookoutEquipmentInferenceSchedulerClient
	if l.mockSvc != nil {
		svc = l.mockSvc
	} else {
		svc = lookoutequipment.NewFromConfig(*opts.Config)
	}

	var resources []resource.Resource

	params := &lookoutequipment.ListInferenceSchedulersInput{}

	paginator := lookoutequipment.NewListInferenceSchedulersPaginator(svc, params)

	for paginator.HasMorePages() {
		resp, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for i := range resp.InferenceSchedulerSummaries {
			item := &resp.InferenceSchedulerSummaries[i]
			resources = append(resources, &LookoutEquipmentInferenceScheduler{
				svc:       svc,
				Name:      item.InferenceSchedulerName,
				ARN:       item.InferenceSchedulerArn,
				ModelName: item.ModelName,
				Status:    string(item.Status),
			})
		}
	}

	return resources, nil
}

type LookoutEquipmentInferenceScheduler struct {
	svc       LookoutEquipmentInferenceSchedulerClient
	Name      *string
	ARN       *string
	ModelName *string
	Status    string
}

func (r *LookoutEquipmentInferenceScheduler) Remove(ctx context.Context) error {
	// A running scheduler must be stopped before it can be deleted. Stopping is asynchronous, so the
	// delete may fail on the first attempt and succeed on a later retry.
	if r.Status == string(lookoutequipmenttypes.InferenceSchedulerStatusRunning) {
		if _, err := r.svc.StopInferenceScheduler(ctx, &lookoutequipment.StopInferenceSchedulerInput{
			InferenceSchedulerName: r.Name,
		}); err != nil {
			return err
		}
		r.Status = string(lookoutequipmenttypes.InferenceSchedulerStatusStopping)
	}

	_, err := r.svc.DeleteInferenceScheduler(ctx, &lookoutequipment.DeleteInferenceSchedulerInput{
		InferenceSchedulerName: r.Name,
	})
	return err
}

func (r *LookoutEquipmentInferenceScheduler) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *LookoutEquipmentInferenceScheduler) String() string {
	return *r.Name
}
