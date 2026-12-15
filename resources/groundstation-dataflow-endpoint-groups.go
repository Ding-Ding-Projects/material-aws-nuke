package resources

import (
	"context"

	"github.com/aws/aws-sdk-go-v2/service/groundstation"

	"github.com/ekristen/libnuke/pkg/registry"
	"github.com/ekristen/libnuke/pkg/resource"
	"github.com/ekristen/libnuke/pkg/types"

	"github.com/ekristen/aws-nuke/v3/pkg/nuke"
)

const GroundStationDataflowEndpointGroupResource = "GroundStationDataflowEndpointGroup"

// GroundStationDataflowEndpointGroupClient is the interface for the groundstation operations used by the
// GroundStationDataflowEndpointGroup lister and resource. It exists so the List and Remove paths can be
// exercised with a mock.
type GroundStationDataflowEndpointGroupClient interface {
	ListDataflowEndpointGroups(ctx context.Context, params *groundstation.ListDataflowEndpointGroupsInput,
		optFns ...func(*groundstation.Options)) (*groundstation.ListDataflowEndpointGroupsOutput, error)
	DeleteDataflowEndpointGroup(ctx context.Context, params *groundstation.DeleteDataflowEndpointGroupInput,
		optFns ...func(*groundstation.Options)) (*groundstation.DeleteDataflowEndpointGroupOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     GroundStationDataflowEndpointGroupResource,
		Scope:    nuke.Account,
		Resource: &GroundStationDataflowEndpointGroup{},
		Lister:   &GroundStationDataflowEndpointGroupLister{},
		DependsOn: []string{
			GroundStationConfigResource,
			GroundStationMissionProfileResource,
		},
	})
}

type GroundStationDataflowEndpointGroupLister struct {
	mockSvc GroundStationDataflowEndpointGroupClient
}

func (l *GroundStationDataflowEndpointGroupLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc GroundStationDataflowEndpointGroupClient
	if l.mockSvc != nil {
		svc = l.mockSvc
	} else {
		svc = groundstation.NewFromConfig(*opts.Config)
	}

	var resources []resource.Resource

	params := &groundstation.ListDataflowEndpointGroupsInput{}

	paginator := groundstation.NewListDataflowEndpointGroupsPaginator(svc, params)

	for paginator.HasMorePages() {
		resp, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for i := range resp.DataflowEndpointGroupList {
			item := &resp.DataflowEndpointGroupList[i]
			resources = append(resources, &GroundStationDataflowEndpointGroup{
				svc: svc,
				ID:  item.DataflowEndpointGroupId,
				ARN: item.DataflowEndpointGroupArn,
			})
		}
	}

	return resources, nil
}

type GroundStationDataflowEndpointGroup struct {
	svc GroundStationDataflowEndpointGroupClient
	ID  *string
	ARN *string
}

func (r *GroundStationDataflowEndpointGroup) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteDataflowEndpointGroup(ctx, &groundstation.DeleteDataflowEndpointGroupInput{
		DataflowEndpointGroupId: r.ID,
	})
	return err
}

func (r *GroundStationDataflowEndpointGroup) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *GroundStationDataflowEndpointGroup) String() string {
	return *r.ID
}
