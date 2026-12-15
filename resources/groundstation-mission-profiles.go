package resources

import (
	"context"

	"github.com/aws/aws-sdk-go-v2/service/groundstation"

	"github.com/ekristen/libnuke/pkg/registry"
	"github.com/ekristen/libnuke/pkg/resource"
	"github.com/ekristen/libnuke/pkg/types"

	"github.com/ekristen/aws-nuke/v3/pkg/nuke"
)

const GroundStationMissionProfileResource = "GroundStationMissionProfile"

// GroundStationMissionProfileClient is the interface for the groundstation operations used by the
// GroundStationMissionProfile lister and resource. It exists so the List and Remove paths can be
// exercised with a mock.
type GroundStationMissionProfileClient interface {
	ListMissionProfiles(ctx context.Context, params *groundstation.ListMissionProfilesInput,
		optFns ...func(*groundstation.Options)) (*groundstation.ListMissionProfilesOutput, error)
	DeleteMissionProfile(ctx context.Context, params *groundstation.DeleteMissionProfileInput,
		optFns ...func(*groundstation.Options)) (*groundstation.DeleteMissionProfileOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     GroundStationMissionProfileResource,
		Scope:    nuke.Account,
		Resource: &GroundStationMissionProfile{},
		Lister:   &GroundStationMissionProfileLister{},
	})
}

type GroundStationMissionProfileLister struct {
	mockSvc GroundStationMissionProfileClient
}

func (l *GroundStationMissionProfileLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc GroundStationMissionProfileClient
	if l.mockSvc != nil {
		svc = l.mockSvc
	} else {
		svc = groundstation.NewFromConfig(*opts.Config)
	}

	var resources []resource.Resource

	params := &groundstation.ListMissionProfilesInput{}

	paginator := groundstation.NewListMissionProfilesPaginator(svc, params)

	for paginator.HasMorePages() {
		resp, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for i := range resp.MissionProfileList {
			item := &resp.MissionProfileList[i]
			resources = append(resources, &GroundStationMissionProfile{
				svc:    svc,
				ID:     item.MissionProfileId,
				Name:   item.Name,
				ARN:    item.MissionProfileArn,
				Region: item.Region,
			})
		}
	}

	return resources, nil
}

type GroundStationMissionProfile struct {
	svc    GroundStationMissionProfileClient
	ID     *string
	Name   *string
	ARN    *string
	Region *string
}

func (r *GroundStationMissionProfile) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteMissionProfile(ctx, &groundstation.DeleteMissionProfileInput{
		MissionProfileId: r.ID,
	})
	return err
}

func (r *GroundStationMissionProfile) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *GroundStationMissionProfile) String() string {
	if r.Name != nil {
		return *r.Name
	}
	return *r.ID
}
