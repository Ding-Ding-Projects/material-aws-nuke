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

const DeadlineFleetResource = "DeadlineFleet"

// DeadlineFleetClient is the interface for the deadline operations used by the Deadline Cloud fleet lister and
// resource. It exists so the List and Remove paths can be exercised with a mock.
type DeadlineFleetClient interface {
	ListFarms(ctx context.Context, params *deadline.ListFarmsInput,
		optFns ...func(*deadline.Options)) (*deadline.ListFarmsOutput, error)
	ListFleets(ctx context.Context, params *deadline.ListFleetsInput,
		optFns ...func(*deadline.Options)) (*deadline.ListFleetsOutput, error)
	DeleteFleet(ctx context.Context, params *deadline.DeleteFleetInput,
		optFns ...func(*deadline.Options)) (*deadline.DeleteFleetOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     DeadlineFleetResource,
		Scope:    nuke.Account,
		Resource: &DeadlineFleet{},
		Lister:   &DeadlineFleetLister{},
		DependsOn: []string{
			DeadlineQueueFleetAssociationResource,
		},
	})
}

type DeadlineFleetLister struct {
	mockSvc DeadlineFleetClient
}

func (l *DeadlineFleetLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc DeadlineFleetClient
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
		params := &deadline.ListFleetsInput{
			FarmId: aws.String(parent),
		}
		paginator := deadline.NewListFleetsPaginator(svc, params)

		for paginator.HasMorePages() {
			resp, err := paginator.NextPage(ctx)
			if err != nil {
				return nil, err
			}

			for i := range resp.Fleets {
				item := &resp.Fleets[i]
				resources = append(resources, &DeadlineFleet{
					svc:       svc,
					ID:        item.FleetId,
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

// DeadlineFleet represents a Deadline Cloud fleet.
type DeadlineFleet struct {
	svc       DeadlineFleetClient
	ID        *string
	FarmID    *string
	Name      *string
	Status    string
	CreatedAt *time.Time
}

func (r *DeadlineFleet) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteFleet(ctx, &deadline.DeleteFleetInput{
		FarmId:  r.FarmID,
		FleetId: r.ID,
	})
	return err
}

func (r *DeadlineFleet) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *DeadlineFleet) String() string {
	return aws.ToString(r.Name)
}
