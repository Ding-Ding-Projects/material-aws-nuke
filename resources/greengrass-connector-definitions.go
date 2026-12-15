package resources

import (
	"context"

	"github.com/aws/aws-sdk-go-v2/service/greengrass"

	"github.com/ekristen/libnuke/pkg/registry"
	"github.com/ekristen/libnuke/pkg/resource"
	"github.com/ekristen/libnuke/pkg/types"

	"github.com/ekristen/aws-nuke/v3/pkg/nuke"
)

const GreengrassConnectorDefinitionResource = "GreengrassConnectorDefinition"

// GreengrassConnectorDefinitionClient is the interface for the greengrass operations used by the
// GreengrassConnectorDefinition lister and resource. It exists so the List and Remove paths can be
// exercised with a mock.
type GreengrassConnectorDefinitionClient interface {
	ListConnectorDefinitions(ctx context.Context, params *greengrass.ListConnectorDefinitionsInput,
		optFns ...func(*greengrass.Options)) (*greengrass.ListConnectorDefinitionsOutput, error)
	DeleteConnectorDefinition(ctx context.Context, params *greengrass.DeleteConnectorDefinitionInput,
		optFns ...func(*greengrass.Options)) (*greengrass.DeleteConnectorDefinitionOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     GreengrassConnectorDefinitionResource,
		Scope:    nuke.Account,
		Resource: &GreengrassConnectorDefinition{},
		Lister:   &GreengrassConnectorDefinitionLister{},
		DependsOn: []string{
			GreengrassGroupResource,
		},
	})
}

type GreengrassConnectorDefinitionLister struct {
	mockSvc GreengrassConnectorDefinitionClient
}

func (l *GreengrassConnectorDefinitionLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc GreengrassConnectorDefinitionClient
	if l.mockSvc != nil {
		svc = l.mockSvc
	} else {
		svc = greengrass.NewFromConfig(*opts.Config)
	}

	var resources []resource.Resource

	params := &greengrass.ListConnectorDefinitionsInput{}

	for {
		resp, err := svc.ListConnectorDefinitions(ctx, params)
		if err != nil {
			return nil, err
		}

		for i := range resp.Definitions {
			item := &resp.Definitions[i]
			resources = append(resources, &GreengrassConnectorDefinition{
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

type GreengrassConnectorDefinition struct {
	svc           GreengrassConnectorDefinitionClient
	ID            *string
	Name          *string
	ARN           *string
	LatestVersion *string
	CreatedAt     *string
	Tags          map[string]string
}

func (r *GreengrassConnectorDefinition) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteConnectorDefinition(ctx, &greengrass.DeleteConnectorDefinitionInput{
		ConnectorDefinitionId: r.ID,
	})
	return err
}

func (r *GreengrassConnectorDefinition) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *GreengrassConnectorDefinition) String() string {
	if r.Name != nil {
		return *r.Name
	}
	return *r.ID
}
