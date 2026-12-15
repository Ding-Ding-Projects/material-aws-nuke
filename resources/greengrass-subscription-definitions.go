package resources

import (
	"context"

	"github.com/aws/aws-sdk-go-v2/service/greengrass"

	"github.com/ekristen/libnuke/pkg/registry"
	"github.com/ekristen/libnuke/pkg/resource"
	"github.com/ekristen/libnuke/pkg/types"

	"github.com/ekristen/aws-nuke/v3/pkg/nuke"
)

const GreengrassSubscriptionDefinitionResource = "GreengrassSubscriptionDefinition"

// GreengrassSubscriptionDefinitionClient is the interface for the greengrass operations used by the
// GreengrassSubscriptionDefinition lister and resource. It exists so the List and Remove paths can be
// exercised with a mock.
type GreengrassSubscriptionDefinitionClient interface {
	ListSubscriptionDefinitions(ctx context.Context, params *greengrass.ListSubscriptionDefinitionsInput,
		optFns ...func(*greengrass.Options)) (*greengrass.ListSubscriptionDefinitionsOutput, error)
	DeleteSubscriptionDefinition(ctx context.Context, params *greengrass.DeleteSubscriptionDefinitionInput,
		optFns ...func(*greengrass.Options)) (*greengrass.DeleteSubscriptionDefinitionOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     GreengrassSubscriptionDefinitionResource,
		Scope:    nuke.Account,
		Resource: &GreengrassSubscriptionDefinition{},
		Lister:   &GreengrassSubscriptionDefinitionLister{},
		DependsOn: []string{
			GreengrassGroupResource,
		},
	})
}

type GreengrassSubscriptionDefinitionLister struct {
	mockSvc GreengrassSubscriptionDefinitionClient
}

func (l *GreengrassSubscriptionDefinitionLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc GreengrassSubscriptionDefinitionClient
	if l.mockSvc != nil {
		svc = l.mockSvc
	} else {
		svc = greengrass.NewFromConfig(*opts.Config)
	}

	var resources []resource.Resource

	params := &greengrass.ListSubscriptionDefinitionsInput{}

	for {
		resp, err := svc.ListSubscriptionDefinitions(ctx, params)
		if err != nil {
			return nil, err
		}

		for i := range resp.Definitions {
			item := &resp.Definitions[i]
			resources = append(resources, &GreengrassSubscriptionDefinition{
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

type GreengrassSubscriptionDefinition struct {
	svc           GreengrassSubscriptionDefinitionClient
	ID            *string
	Name          *string
	ARN           *string
	LatestVersion *string
	CreatedAt     *string
	Tags          map[string]string
}

func (r *GreengrassSubscriptionDefinition) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteSubscriptionDefinition(ctx, &greengrass.DeleteSubscriptionDefinitionInput{
		SubscriptionDefinitionId: r.ID,
	})
	return err
}

func (r *GreengrassSubscriptionDefinition) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *GreengrassSubscriptionDefinition) String() string {
	if r.Name != nil {
		return *r.Name
	}
	return *r.ID
}
