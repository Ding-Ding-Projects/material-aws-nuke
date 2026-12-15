package resources

import (
	"context"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/entityresolution"

	"github.com/ekristen/libnuke/pkg/registry"
	"github.com/ekristen/libnuke/pkg/resource"
	"github.com/ekristen/libnuke/pkg/types"

	"github.com/ekristen/aws-nuke/v3/pkg/nuke"
)

const EntityResolutionSchemaMappingResource = "EntityResolutionSchemaMapping"

// EntityResolutionSchemaMappingClient is the interface for the entityresolution operations used by the Entity
// Resolution schema mapping lister and resource. It exists so the List and Remove paths can be exercised with a
// mock.
type EntityResolutionSchemaMappingClient interface {
	ListSchemaMappings(ctx context.Context, params *entityresolution.ListSchemaMappingsInput,
		optFns ...func(*entityresolution.Options)) (*entityresolution.ListSchemaMappingsOutput, error)
	ListTagsForResource(ctx context.Context, params *entityresolution.ListTagsForResourceInput,
		optFns ...func(*entityresolution.Options)) (*entityresolution.ListTagsForResourceOutput, error)
	DeleteSchemaMapping(ctx context.Context, params *entityresolution.DeleteSchemaMappingInput,
		optFns ...func(*entityresolution.Options)) (*entityresolution.DeleteSchemaMappingOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     EntityResolutionSchemaMappingResource,
		Scope:    nuke.Account,
		Resource: &EntityResolutionSchemaMapping{},
		Lister:   &EntityResolutionSchemaMappingLister{},
		DependsOn: []string{
			EntityResolutionMatchingWorkflowResource,
			EntityResolutionIDMappingWorkflowResource,
		},
	})
}

type EntityResolutionSchemaMappingLister struct {
	mockSvc EntityResolutionSchemaMappingClient
}

func (l *EntityResolutionSchemaMappingLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc EntityResolutionSchemaMappingClient
	if l.mockSvc != nil {
		svc = l.mockSvc
	} else {
		svc = entityresolution.NewFromConfig(*opts.Config)
	}

	var resources []resource.Resource

	params := &entityresolution.ListSchemaMappingsInput{}
	paginator := entityresolution.NewListSchemaMappingsPaginator(svc, params)

	for paginator.HasMorePages() {
		resp, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for i := range resp.SchemaList {
			item := &resp.SchemaList[i]
			tags := map[string]string{}
			tagsResp, err := svc.ListTagsForResource(ctx, &entityresolution.ListTagsForResourceInput{
				ResourceArn: item.SchemaArn,
			})
			if err != nil {
				opts.Logger.WithError(err).Warnf("unable to fetch tags for Entity Resolution schema mapping: %s",
					aws.ToString(item.SchemaArn))
			} else {
				for k, v := range tagsResp.Tags {
					tags[k] = v
				}
			}

			resources = append(resources, &EntityResolutionSchemaMapping{
				svc:          svc,
				Name:         item.SchemaName,
				ARN:          item.SchemaArn,
				HasWorkflows: item.HasWorkflows,
				CreatedAt:    item.CreatedAt,
				Tags:         tags,
			})
		}
	}

	return resources, nil
}

// EntityResolutionSchemaMapping represents an Entity Resolution schema mapping.
type EntityResolutionSchemaMapping struct {
	svc          EntityResolutionSchemaMappingClient
	Name         *string
	ARN          *string
	HasWorkflows *bool
	CreatedAt    *time.Time
	Tags         map[string]string
}

func (r *EntityResolutionSchemaMapping) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteSchemaMapping(ctx, &entityresolution.DeleteSchemaMappingInput{
		SchemaName: r.Name,
	})
	return err
}

func (r *EntityResolutionSchemaMapping) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *EntityResolutionSchemaMapping) String() string {
	return aws.ToString(r.Name)
}
