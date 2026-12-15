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

const DeadlineQueueResource = "DeadlineQueue"

// DeadlineQueueClient is the interface for the deadline operations used by the Deadline Cloud queue lister and
// resource. It exists so the List and Remove paths can be exercised with a mock.
type DeadlineQueueClient interface {
	ListFarms(ctx context.Context, params *deadline.ListFarmsInput,
		optFns ...func(*deadline.Options)) (*deadline.ListFarmsOutput, error)
	ListQueues(ctx context.Context, params *deadline.ListQueuesInput,
		optFns ...func(*deadline.Options)) (*deadline.ListQueuesOutput, error)
	DeleteQueue(ctx context.Context, params *deadline.DeleteQueueInput,
		optFns ...func(*deadline.Options)) (*deadline.DeleteQueueOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     DeadlineQueueResource,
		Scope:    nuke.Account,
		Resource: &DeadlineQueue{},
		Lister:   &DeadlineQueueLister{},
		DependsOn: []string{
			DeadlineQueueFleetAssociationResource,
			DeadlineQueueLimitAssociationResource,
		},
	})
}

type DeadlineQueueLister struct {
	mockSvc DeadlineQueueClient
}

func (l *DeadlineQueueLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc DeadlineQueueClient
	if l.mockSvc != nil {
		svc = l.mockSvc
	} else {
		svc = deadline.NewFromConfig(*opts.Config)
	}

	var resources []resource.Resource

	var parents []string

	parentParams := &deadline.ListFarmsInput{}
	parentPaginator := deadline.NewListFarmsPaginator(svc, parentParams)
	for parentPaginator.HasMorePages() {
		parentPage, err := parentPaginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}
		for i := range parentPage.Farms {
			p := &parentPage.Farms[i]
			parents = append(parents, aws.ToString(p.FarmId))
		}
	}

	for _, parent := range parents {
		params := &deadline.ListQueuesInput{
			FarmId: aws.String(parent),
		}
		paginator := deadline.NewListQueuesPaginator(svc, params)

		for paginator.HasMorePages() {
			resp, err := paginator.NextPage(ctx)
			if err != nil {
				return nil, err
			}

			for i := range resp.Queues {
				item := &resp.Queues[i]
				resources = append(resources, &DeadlineQueue{
					svc:       svc,
					ID:        item.QueueId,
					FarmID:    item.FarmId,
					Name:      item.DisplayName,
					Status:    string(item.Status),
					CreatedAt: item.CreatedAt,
				})
			}
		}
	}

	return resources, nil
}

// DeadlineQueue represents a Deadline Cloud queue.
type DeadlineQueue struct {
	svc       DeadlineQueueClient
	ID        *string
	FarmID    *string
	Name      *string
	Status    string
	CreatedAt *time.Time
}

func (r *DeadlineQueue) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteQueue(ctx, &deadline.DeleteQueueInput{
		FarmId:  r.FarmID,
		QueueId: r.ID,
	})
	return err
}

func (r *DeadlineQueue) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *DeadlineQueue) String() string {
	return aws.ToString(r.Name)
}
