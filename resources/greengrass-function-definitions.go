package resources

import (
	"context"

	"github.com/aws/aws-sdk-go-v2/service/greengrass"

	"github.com/ekristen/libnuke/pkg/registry"
	"github.com/ekristen/libnuke/pkg/resource"
	"github.com/ekristen/libnuke/pkg/types"

	"github.com/ekristen/aws-nuke/v3/pkg/nuke"
)

const GreengrassFunctionDefinitionResource = "GreengrassFunctionDefinition"

// GreengrassFunctionDefinitionClient is the interface for the greengrass operations used by the
// GreengrassFunctionDefinition lister and resource. It exists so the List and Remove paths can be
// exercised with a mock.
type GreengrassFunctionDefinitionClient interface {
	ListFunctionDefinitions(ctx context.Context, params *greengrass.ListFunctionDefinitionsInput,
		optFns ...func(*greengrass.Options)) (*greengrass.ListFunctionDefinitionsOutput, error)
	DeleteFunctionDefinition(ctx context.Context, params *greengrass.DeleteFunctionDefinitionInput,
		optFns ...func(*greengrass.Options)) (*greengrass.DeleteFunctionDefinitionOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     GreengrassFunctionDefinitionResource,
		Scope:    nuke.Account,
		Resource: &GreengrassFunctionDefinition{},
		Lister:   &GreengrassFunctionDefinitionLister{},
		DependsOn: []string{
			GreengrassGroupResource,
		},
	})
}

type GreengrassFunctionDefinitionLister struct {
	mockSvc GreengrassFunctionDefinitionClient
}

func (l *GreengrassFunctionDefinitionLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc GreengrassFunctionDefinitionClient
	if l.mockSvc != nil {
		svc = l.mockSvc
	} else {
		svc = greengrass.NewFromConfig(*opts.Config)
	}

	var resources []resource.Resource

	params := &greengrass.ListFunctionDefinitionsInput{}

	for {
		resp, err := svc.ListFunctionDefinitions(ctx, params)
		if err != nil {
			return nil, err
		}

		for i := range resp.Definitions {
			item := &resp.Definitions[i]
			resources = append(resources, &GreengrassFunctionDefinition{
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

type GreengrassFunctionDefinition struct {
	svc           GreengrassFunctionDefinitionClient
	ID            *string
	Name          *string
	ARN           *string
	LatestVersion *string
	CreatedAt     *string
	Tags          map[string]string
}

func (r *GreengrassFunctionDefinition) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteFunctionDefinition(ctx, &greengrass.DeleteFunctionDefinitionInput{
		FunctionDefinitionId: r.ID,
	})
	return err
}

func (r *GreengrassFunctionDefinition) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *GreengrassFunctionDefinition) String() string {
	if r.Name != nil {
		return *r.Name
	}
	return *r.ID
}
