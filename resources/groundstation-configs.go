package resources

import (
	"context"

	"github.com/aws/aws-sdk-go-v2/service/groundstation"
	groundstationtypes "github.com/aws/aws-sdk-go-v2/service/groundstation/types"

	"github.com/ekristen/libnuke/pkg/registry"
	"github.com/ekristen/libnuke/pkg/resource"
	"github.com/ekristen/libnuke/pkg/types"

	"github.com/ekristen/aws-nuke/v3/pkg/nuke"
)

const GroundStationConfigResource = "GroundStationConfig"

// GroundStationConfigClient is the interface for the groundstation operations used by the
// GroundStationConfig lister and resource. It exists so the List and Remove paths can be
// exercised with a mock.
type GroundStationConfigClient interface {
	ListConfigs(ctx context.Context, params *groundstation.ListConfigsInput,
		optFns ...func(*groundstation.Options)) (*groundstation.ListConfigsOutput, error)
	DeleteConfig(ctx context.Context, params *groundstation.DeleteConfigInput,
		optFns ...func(*groundstation.Options)) (*groundstation.DeleteConfigOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     GroundStationConfigResource,
		Scope:    nuke.Account,
		Resource: &GroundStationConfig{},
		Lister:   &GroundStationConfigLister{},
		DependsOn: []string{
			GroundStationMissionProfileResource,
		},
	})
}

type GroundStationConfigLister struct {
	mockSvc GroundStationConfigClient
}

func (l *GroundStationConfigLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc GroundStationConfigClient
	if l.mockSvc != nil {
		svc = l.mockSvc
	} else {
		svc = groundstation.NewFromConfig(*opts.Config)
	}

	var resources []resource.Resource

	params := &groundstation.ListConfigsInput{}

	paginator := groundstation.NewListConfigsPaginator(svc, params)

	for paginator.HasMorePages() {
		resp, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for i := range resp.ConfigList {
			item := &resp.ConfigList[i]
			resources = append(resources, &GroundStationConfig{
				svc:  svc,
				ID:   item.ConfigId,
				Name: item.Name,
				ARN:  item.ConfigArn,
				Type: string(item.ConfigType),
			})
		}
	}

	return resources, nil
}

type GroundStationConfig struct {
	svc  GroundStationConfigClient
	ID   *string
	Name *string
	ARN  *string
	Type string
}

func (r *GroundStationConfig) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteConfig(ctx, &groundstation.DeleteConfigInput{
		ConfigId:   r.ID,
		ConfigType: groundstationtypes.ConfigCapabilityType(r.Type),
	})
	return err
}

func (r *GroundStationConfig) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *GroundStationConfig) String() string {
	if r.Name != nil {
		return *r.Name
	}
	return *r.ID
}
