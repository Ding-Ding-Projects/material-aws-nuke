package resources

import (
	"context"

	"github.com/aws/aws-sdk-go-v2/service/greengrass"

	"github.com/ekristen/libnuke/pkg/registry"
	"github.com/ekristen/libnuke/pkg/resource"
	"github.com/ekristen/libnuke/pkg/types"

	"github.com/ekristen/aws-nuke/v3/pkg/nuke"
)

const GreengrassDeviceDefinitionResource = "GreengrassDeviceDefinition"

// GreengrassDeviceDefinitionClient is the interface for the greengrass operations used by the
// GreengrassDeviceDefinition lister and resource. It exists so the List and Remove paths can be
// exercised with a mock.
type GreengrassDeviceDefinitionClient interface {
	ListDeviceDefinitions(ctx context.Context, params *greengrass.ListDeviceDefinitionsInput,
		optFns ...func(*greengrass.Options)) (*greengrass.ListDeviceDefinitionsOutput, error)
	DeleteDeviceDefinition(ctx context.Context, params *greengrass.DeleteDeviceDefinitionInput,
		optFns ...func(*greengrass.Options)) (*greengrass.DeleteDeviceDefinitionOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     GreengrassDeviceDefinitionResource,
		Scope:    nuke.Account,
		Resource: &GreengrassDeviceDefinition{},
		Lister:   &GreengrassDeviceDefinitionLister{},
		DependsOn: []string{
			GreengrassGroupResource,
		},
	})
}

type GreengrassDeviceDefinitionLister struct {
	mockSvc GreengrassDeviceDefinitionClient
}

func (l *GreengrassDeviceDefinitionLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc GreengrassDeviceDefinitionClient
	if l.mockSvc != nil {
		svc = l.mockSvc
	} else {
		svc = greengrass.NewFromConfig(*opts.Config)
	}

	var resources []resource.Resource

	params := &greengrass.ListDeviceDefinitionsInput{}

	for {
		resp, err := svc.ListDeviceDefinitions(ctx, params)
		if err != nil {
			return nil, err
		}

		for i := range resp.Definitions {
			item := &resp.Definitions[i]
			resources = append(resources, &GreengrassDeviceDefinition{
				svc:           svc,
				ID:            item.Id,
				Name:          item.Name,
				ARN:           item.Arn,
				LatestVersion: item.LatestVersion,
				CreatedAt:     item.CreationTimestamp,
				Tags:          item.Tags,
			})
		}

		if resp.NextToken == nil || *resp.NextToken == "" {
			break
		}
		params.NextToken = resp.NextToken
	}

	return resources, nil
}

type GreengrassDeviceDefinition struct {
	svc           GreengrassDeviceDefinitionClient
	ID            *string
	Name          *string
	ARN           *string
	LatestVersion *string
	CreatedAt     *string
	Tags          map[string]string
}

func (r *GreengrassDeviceDefinition) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteDeviceDefinition(ctx, &greengrass.DeleteDeviceDefinitionInput{
		DeviceDefinitionId: r.ID,
	})
	return err
}

func (r *GreengrassDeviceDefinition) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *GreengrassDeviceDefinition) String() string {
	if r.Name != nil {
		return *r.Name
	}
	return *r.ID
}
