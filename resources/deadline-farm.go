package resources

import (
	"context"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/deadline"

	"github.com/ekristen/libnuke/pkg/registry"
	"github.com/ekristen/libnuke/pkg/resource"
	"github.com/ekristen/libnuke/pkg/types"

	"github.com/ekristen/aws-nuke/v3/pkg/nuke"
)

const DeadlineFarmResource = "DeadlineFarm"

// DeadlineFarmClient is the interface for the deadline operations used by the Deadline Cloud farm lister and
// resource. It exists so the List and Remove paths can be exercised with a mock.
type DeadlineFarmClient interface {
	ListFarms(ctx context.Context, params *deadline.ListFarmsInput,
		optFns ...func(*deadline.Options)) (*deadline.ListFarmsOutput, error)
	DeleteFarm(ctx context.Context, params *deadline.DeleteFarmInput,
		optFns ...func(*deadline.Options)) (*deadline.DeleteFarmOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     DeadlineFarmResource,
		Scope:    nuke.Account,
		Resource: &DeadlineFarm{},
		Lister:   &DeadlineFarmLister{},
		DependsOn: []string{
			DeadlineQueueResource,
			DeadlineFleetResource,
			DeadlineQueueFleetAssociationResource,
			DeadlineQueueLimitAssociationResource,
			DeadlineStorageProfileResource,
			DeadlineBudgetResource,
			DeadlineLimitResource,
		},
	})
}

type DeadlineFarmLister struct {
	mockSvc DeadlineFarmClient
}

func (l *DeadlineFarmLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc DeadlineFarmClient
	if l.mockSvc != nil {
		svc = l.mockSvc
	} else {
		svc = deadline.NewFromConfig(*opts.Config)
	}

	var resources []resource.Resource

	params := &deadline.ListFarmsInput{}
	paginator := deadline.NewListFarmsPaginator(svc, params)

	for paginator.HasMorePages() {
		resp, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for i := range resp.Farms {
			item := &resp.Farms[i]
			resources = append(resources, &DeadlineFarm{
				svc:       svc,
				ID:        item.FarmId,
				Name:      item.DisplayName,
				CreatedAt: item.CreatedAt,
			})
		}
	}

	return resources, nil
}

// DeadlineFarm represents a Deadline Cloud farm.
type DeadlineFarm struct {
	svc       DeadlineFarmClient
	ID        *string
	Name      *string
	CreatedAt *time.Time
}

func (r *DeadlineFarm) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteFarm(ctx, &deadline.DeleteFarmInput{
		FarmId: r.ID,
	})
	return err
}

func (r *DeadlineFarm) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *DeadlineFarm) String() string {
	return aws.ToString(r.Name)
}
