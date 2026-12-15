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

const DeadlineQueueFleetAssociationResource = "DeadlineQueueFleetAssociation"

// DeadlineQueueFleetAssociationClient is the interface for the deadline operations used by the Deadline Cloud
// queue-fleet association lister and resource. It exists so the List and Remove paths can be exercised with a
// mock.
type DeadlineQueueFleetAssociationClient interface {
	ListFarms(ctx context.Context, params *deadline.ListFarmsInput,
		optFns ...func(*deadline.Options)) (*deadline.ListFarmsOutput, error)
	ListQueueFleetAssociations(ctx context.Context, params *deadline.ListQueueFleetAssociationsInput,
		optFns ...func(*deadline.Options)) (*deadline.ListQueueFleetAssociationsOutput, error)
	UpdateQueueFleetAssociation(ctx context.Context, params *deadline.UpdateQueueFleetAssociationInput,
		optFns ...func(*deadline.Options)) (*deadline.UpdateQueueFleetAssociationOutput, error)
	DeleteQueueFleetAssociation(ctx context.Context, params *deadline.DeleteQueueFleetAssociationInput,
		optFns ...func(*deadline.Options)) (*deadline.DeleteQueueFleetAssociationOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     DeadlineQueueFleetAssociationResource,
		Scope:    nuke.Account,
		Resource: &DeadlineQueueFleetAssociation{},
		Lister:   &DeadlineQueueFleetAssociationLister{},
	})
}

type DeadlineQueueFleetAssociationLister struct {
	mockSvc DeadlineQueueFleetAssociationClient
}

func (l *DeadlineQueueFleetAssociationLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc DeadlineQueueFleetAssociationClient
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
		params := &deadline.ListQueueFleetAssociationsInput{
			FarmId: aws.String(parent),
		}
		paginator := deadline.NewListQueueFleetAssociationsPaginator(svc, params)

		for paginator.HasMorePages() {
			resp, err := paginator.NextPage(ctx)
			if err != nil {
				return nil, err
			}

			for i := range resp.QueueFleetAssociations {
				item := &resp.QueueFleetAssociations[i]
				resources = append(resources, &DeadlineQueueFleetAssociation{
					svc:       svc,
					FarmID:    aws.String(parent),
					QueueID:   item.QueueId,
					FleetID:   item.FleetId,
					Status:    string(item.Status),
					CreatedAt: item.CreatedAt,
				})
			}
		}
	}

	return resources, nil
}

// DeadlineQueueFleetAssociation represents a Deadline Cloud queue-fleet association.
type DeadlineQueueFleetAssociation struct {
	svc       DeadlineQueueFleetAssociationClient
	FarmID    *string
	QueueID   *string
	FleetID   *string
	Status    string
	CreatedAt *time.Time
}

func (r *DeadlineQueueFleetAssociation) Remove(ctx context.Context) error {
	// An association has to be stopped before it can be deleted. Ask the service to stop it and
	// cancel running tasks; the delete is retried by aws-nuke until the stop has completed.
	if r.Status != string(deadlinetypes.QueueFleetAssociationStatusStopped) &&
		r.Status != string(deadlinetypes.QueueFleetAssociationStatusStopSchedulingAndCancelTasks) {
		_, err := r.svc.UpdateQueueFleetAssociation(ctx, &deadline.UpdateQueueFleetAssociationInput{
			FarmId:  r.FarmID,
			QueueId: r.QueueID,
			FleetId: r.FleetID,
			Status:  deadlinetypes.UpdateQueueFleetAssociationStatusStopSchedulingAndCancelTasks,
		})
		if err != nil {
			return err
		}
		r.Status = string(deadlinetypes.QueueFleetAssociationStatusStopSchedulingAndCancelTasks)
	}

	_, err := r.svc.DeleteQueueFleetAssociation(ctx, &deadline.DeleteQueueFleetAssociationInput{
		FarmId:  r.FarmID,
		QueueId: r.QueueID,
		FleetId: r.FleetID,
	})
	return err
}

func (r *DeadlineQueueFleetAssociation) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *DeadlineQueueFleetAssociation) String() string {
	return aws.ToString(r.QueueID) + " -> " + aws.ToString(r.FleetID)
}
