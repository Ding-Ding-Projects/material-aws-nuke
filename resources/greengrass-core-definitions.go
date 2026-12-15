package resources

import (
	"context"

	"github.com/aws/aws-sdk-go-v2/service/greengrass"

	"github.com/ekristen/libnuke/pkg/registry"
	"github.com/ekristen/libnuke/pkg/resource"
	"github.com/ekristen/libnuke/pkg/types"

	"github.com/ekristen/aws-nuke/v3/pkg/nuke"
)

const GreengrassCoreDefinitionResource = "GreengrassCoreDefinition"

// GreengrassCoreDefinitionClient is the interface for the greengrass operations used by the
// GreengrassCoreDefinition lister and resource. It exists so the List and Remove paths can be
// exercised with a mock.
type GreengrassCoreDefinitionClient interface {
	ListCoreDefinitions(ctx context.Context, params *greengrass.ListCoreDefinitionsInput,
		optFns ...func(*greengrass.Options)) (*greengrass.ListCoreDefinitionsOutput, error)
	DeleteCoreDefinition(ctx context.Context, params *greengrass.DeleteCoreDefinitionInput,
		optFns ...func(*greengrass.Options)) (*greengrass.DeleteCoreDefinitionOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     GreengrassCoreDefinitionResource,
		Scope:    nuke.Account,
		Resource: &GreengrassCoreDefinition{},
		Lister:   &GreengrassCoreDefinitionLister{},
		DependsOn: []string{
			GreengrassGroupResource,
		},
	})
}

type GreengrassCoreDefinitionLister struct {
	mockSvc GreengrassCoreDefinitionClient
}

func (l *GreengrassCoreDefinitionLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc GreengrassCoreDefinitionClient
	if l.mockSvc != nil {
		svc = l.mockSvc
	} else {
		svc = greengrass.NewFromConfig(*opts.Config)
	}

	var resources []resource.Resource

	params := &greengrass.ListCoreDefinitionsInput{}

	for {
		resp, err := svc.ListCoreDefinitions(ctx, params)
		if err != nil {
			return nil, err
		}

		for i := range resp.Definitions {
			item := &resp.Definitions[i]
			resources = append(resources, &GreengrassCoreDefinition{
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

type GreengrassCoreDefinition struct {
	svc           GreengrassCoreDefinitionClient
	ID            *string
	Name          *string
	ARN           *string
	LatestVersion *string
	CreatedAt     *string
	Tags          map[string]string
}

func (r *GreengrassCoreDefinition) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteCoreDefinition(ctx, &greengrass.DeleteCoreDefinitionInput{
		CoreDefinitionId: r.ID,
	})
	return err
}

func (r *GreengrassCoreDefinition) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *GreengrassCoreDefinition) String() string {
	if r.Name != nil {
		return *r.Name
	}
	return *r.ID
}
