package resources

import (
	"context"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/deadline"
	deadlinetypes "github.com/aws/aws-sdk-go-v2/service/deadline/types"

	"github.com/ekristen/libnuke/pkg/registry"
	"github.com/ekristen/libnuke/pkg/resource"
	"github.com/ekristen/libnuke/pkg/types"

	"github.com/ekristen/aws-nuke/v3/pkg/nuke"
)

const DeadlineQueueLimitAssociationResource = "DeadlineQueueLimitAssociation"

// DeadlineQueueLimitAssociationClient is the interface for the deadline operations used by the Deadline Cloud
// queue-limit association lister and resource. It exists so the List and Remove paths can be exercised with a
// mock.
type DeadlineQueueLimitAssociationClient interface {
	ListFarms(ctx context.Context, params *deadline.ListFarmsInput,
		optFns ...func(*deadline.Options)) (*deadline.ListFarmsOutput, error)
	ListQueueLimitAssociations(ctx context.Context, params *deadline.ListQueueLimitAssociationsInput,
		optFns ...func(*deadline.Options)) (*deadline.ListQueueLimitAssociationsOutput, error)
	UpdateQueueLimitAssociation(ctx context.Context, params *deadline.UpdateQueueLimitAssociationInput,
		optFns ...func(*deadline.Options)) (*deadline.UpdateQueueLimitAssociationOutput, error)
	DeleteQueueLimitAssociation(ctx context.Context, params *deadline.DeleteQueueLimitAssociationInput,
		optFns ...func(*deadline.Options)) (*deadline.DeleteQueueLimitAssociationOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     DeadlineQueueLimitAssociationResource,
		Scope:    nuke.Account,
		Resource: &DeadlineQueueLimitAssociation{},
		Lister:   &DeadlineQueueLimitAssociationLister{},
	})
}

type DeadlineQueueLimitAssociationLister struct {
	mockSvc DeadlineQueueLimitAssociationClient
}

func (l *DeadlineQueueLimitAssociationLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc DeadlineQueueLimitAssociationClient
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
		params := &deadline.ListQueueLimitAssociationsInput{
			FarmId: aws.String(parent),
		}
		paginator := deadline.NewListQueueLimitAssociationsPaginator(svc, params)

		for paginator.HasMorePages() {
			resp, err := paginator.NextPage(ctx)
			if err != nil {
				return nil, err
			}

			for i := range resp.QueueLimitAssociations {
				item := &resp.QueueLimitAssociations[i]
				resources = append(resources, &DeadlineQueueLimitAssociation{
					svc:       svc,
					FarmID:    aws.String(parent),
					QueueID:   item.QueueId,
					LimitID:   item.LimitId,
					Status:    string(item.Status),
					CreatedAt: item.CreatedAt,
				})
			}
		}
	}

	return resources, nil
}

// DeadlineQueueLimitAssociation represents a Deadline Cloud queue-limit association.
type DeadlineQueueLimitAssociation struct {
	svc       DeadlineQueueLimitAssociationClient
	FarmID    *string
	QueueID   *string
	LimitID   *string
	Status    string
	CreatedAt *time.Time
}

func (r *DeadlineQueueLimitAssociation) Remove(ctx context.Context) error {
	// An association has to be stopped before it can be deleted. Ask the service to stop it and
	// cancel running tasks; the delete is retried by aws-nuke until the stop has completed.
	if r.Status != string(deadlinetypes.QueueLimitAssociationStatusStopped) &&
		r.Status != string(deadlinetypes.QueueLimitAssociationStatusStopLimitUsageAndCancelTasks) {
		_, err := r.svc.UpdateQueueLimitAssociation(ctx, &deadline.UpdateQueueLimitAssociationInput{
			FarmId:  r.FarmID,
			QueueId: r.QueueID,
			LimitId: r.LimitID,
			Status:  deadlinetypes.UpdateQueueLimitAssociationStatusStopLimitUsageAndCancelTasks,
		})
		if err != nil {
			return err
		}
		r.Status = string(deadlinetypes.QueueLimitAssociationStatusStopLimitUsageAndCancelTasks)
	}

	_, err := r.svc.DeleteQueueLimitAssociation(ctx, &deadline.DeleteQueueLimitAssociationInput{
		FarmId:  r.FarmID,
		QueueId: r.QueueID,
		LimitId: r.LimitID,
	})
	return err
}

func (r *DeadlineQueueLimitAssociation) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *DeadlineQueueLimitAssociation) String() string {
	return aws.ToString(r.QueueID) + " -> " + aws.ToString(r.LimitID)
}
