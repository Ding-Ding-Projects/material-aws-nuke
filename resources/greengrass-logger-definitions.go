package resources

import (
	"context"

	"github.com/aws/aws-sdk-go-v2/service/greengrass"

	"github.com/ekristen/libnuke/pkg/registry"
	"github.com/ekristen/libnuke/pkg/resource"
	"github.com/ekristen/libnuke/pkg/types"

	"github.com/ekristen/aws-nuke/v3/pkg/nuke"
)

const GreengrassLoggerDefinitionResource = "GreengrassLoggerDefinition"

// GreengrassLoggerDefinitionClient is the interface for the greengrass operations used by the
// GreengrassLoggerDefinition lister and resource. It exists so the List and Remove paths can be
// exercised with a mock.
type GreengrassLoggerDefinitionClient interface {
	ListLoggerDefinitions(ctx context.Context, params *greengrass.ListLoggerDefinitionsInput,
		optFns ...func(*greengrass.Options)) (*greengrass.ListLoggerDefinitionsOutput, error)
	DeleteLoggerDefinition(ctx context.Context, params *greengrass.DeleteLoggerDefinitionInput,
		optFns ...func(*greengrass.Options)) (*greengrass.DeleteLoggerDefinitionOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     GreengrassLoggerDefinitionResource,
		Scope:    nuke.Account,
		Resource: &GreengrassLoggerDefinition{},
		Lister:   &GreengrassLoggerDefinitionLister{},
		DependsOn: []string{
			GreengrassGroupResource,
		},
	})
}

type GreengrassLoggerDefinitionLister struct {
	mockSvc GreengrassLoggerDefinitionClient
}

func (l *GreengrassLoggerDefinitionLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc GreengrassLoggerDefinitionClient
	if l.mockSvc != nil {
		svc = l.mockSvc
	} else {
		svc = greengrass.NewFromConfig(*opts.Config)
	}

	var resources []resource.Resource

	params := &greengrass.ListLoggerDefinitionsInput{}

	for {
		resp, err := svc.ListLoggerDefinitions(ctx, params)
		if err != nil {
			return nil, err
		}

		for i := range resp.Definitions {
			item := &resp.Definitions[i]
			resources = append(resources, &GreengrassLoggerDefinition{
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

type GreengrassLoggerDefinition struct {
	svc           GreengrassLoggerDefinitionClient
	ID            *string
	Name          *string
	ARN           *string
	LatestVersion *string
	CreatedAt     *string
	Tags          map[string]string
}

func (r *GreengrassLoggerDefinition) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteLoggerDefinition(ctx, &greengrass.DeleteLoggerDefinitionInput{
		LoggerDefinitionId: r.ID,
	})
	return err
}

func (r *GreengrassLoggerDefinition) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *GreengrassLoggerDefinition) String() string {
	if r.Name != nil {
		return *r.Name
	}
	return *r.ID
}
