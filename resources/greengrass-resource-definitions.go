package resources

import (
	"context"

	"github.com/aws/aws-sdk-go-v2/service/greengrass"

	"github.com/ekristen/libnuke/pkg/registry"
	"github.com/ekristen/libnuke/pkg/resource"
	"github.com/ekristen/libnuke/pkg/types"

	"github.com/ekristen/aws-nuke/v3/pkg/nuke"
)

const GreengrassResourceDefinitionResource = "GreengrassResourceDefinition"

// GreengrassResourceDefinitionClient is the interface for the greengrass operations used by the
// GreengrassResourceDefinition lister and resource. It exists so the List and Remove paths can be
// exercised with a mock.
type GreengrassResourceDefinitionClient interface {
	ListResourceDefinitions(ctx context.Context, params *greengrass.ListResourceDefinitionsInput,
		optFns ...func(*greengrass.Options)) (*greengrass.ListResourceDefinitionsOutput, error)
	DeleteResourceDefinition(ctx context.Context, params *greengrass.DeleteResourceDefinitionInput,
		optFns ...func(*greengrass.Options)) (*greengrass.DeleteResourceDefinitionOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     GreengrassResourceDefinitionResource,
		Scope:    nuke.Account,
		Resource: &GreengrassResourceDefinition{},
		Lister:   &GreengrassResourceDefinitionLister{},
		DependsOn: []string{
			GreengrassGroupResource,
		},
	})
}

type GreengrassResourceDefinitionLister struct {
	mockSvc GreengrassResourceDefinitionClient
}

func (l *GreengrassResourceDefinitionLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc GreengrassResourceDefinitionClient
	if l.mockSvc != nil {
		svc = l.mockSvc
	} else {
		svc = greengrass.NewFromConfig(*opts.Config)
	}

	var resources []resource.Resource

	params := &greengrass.ListResourceDefinitionsInput{}

	for {
		resp, err := svc.ListResourceDefinitions(ctx, params)
		if err != nil {
			return nil, err
		}

		for i := range resp.Definitions {
			item := &resp.Definitions[i]
			resources = append(resources, &GreengrassResourceDefinition{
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

type GreengrassResourceDefinition struct {
	svc           GreengrassResourceDefinitionClient
	ID            *string
	Name          *string
	ARN           *string
	LatestVersion *string
	CreatedAt     *string
	Tags          map[string]string
}

func (r *GreengrassResourceDefinition) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteResourceDefinition(ctx, &greengrass.DeleteResourceDefinitionInput{
		ResourceDefinitionId: r.ID,
	})
	return err
}

func (r *GreengrassResourceDefinition) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *GreengrassResourceDefinition) String() string {
	if r.Name != nil {
		return *r.Name
	}
	return *r.ID
}
