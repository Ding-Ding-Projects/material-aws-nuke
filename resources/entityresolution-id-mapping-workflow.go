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

const EntityResolutionIDMappingWorkflowResource = "EntityResolutionIDMappingWorkflow"

// EntityResolutionIDMappingWorkflowClient is the interface for the entityresolution operations used by the
// Entity Resolution ID mapping workflow lister and resource. It exists so the List and Remove paths can be
// exercised with a mock.
type EntityResolutionIDMappingWorkflowClient interface {
	ListIdMappingWorkflows(ctx context.Context, params *entityresolution.ListIdMappingWorkflowsInput,
		optFns ...func(*entityresolution.Options)) (*entityresolution.ListIdMappingWorkflowsOutput, error)
	ListTagsForResource(ctx context.Context, params *entityresolution.ListTagsForResourceInput,
		optFns ...func(*entityresolution.Options)) (*entityresolution.ListTagsForResourceOutput, error)
	DeleteIdMappingWorkflow(ctx context.Context, params *entityresolution.DeleteIdMappingWorkflowInput,
		optFns ...func(*entityresolution.Options)) (*entityresolution.DeleteIdMappingWorkflowOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     EntityResolutionIDMappingWorkflowResource,
		Scope:    nuke.Account,
		Resource: &EntityResolutionIDMappingWorkflow{},
		Lister:   &EntityResolutionIDMappingWorkflowLister{},
	})
}

type EntityResolutionIDMappingWorkflowLister struct {
	mockSvc EntityResolutionIDMappingWorkflowClient
}

func (l *EntityResolutionIDMappingWorkflowLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc EntityResolutionIDMappingWorkflowClient
	if l.mockSvc != nil {
		svc = l.mockSvc
	} else {
		svc = entityresolution.NewFromConfig(*opts.Config)
	}

	var resources []resource.Resource

	params := &entityresolution.ListIdMappingWorkflowsInput{}
	paginator := entityresolution.NewListIdMappingWorkflowsPaginator(svc, params)

	for paginator.HasMorePages() {
		resp, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for i := range resp.WorkflowSummaries {
			item := &resp.WorkflowSummaries[i]
			tags := map[string]string{}
			tagsResp, err := svc.ListTagsForResource(ctx, &entityresolution.ListTagsForResourceInput{
				ResourceArn: item.WorkflowArn,
			})
			if err != nil {
				opts.Logger.WithError(err).Warnf("unable to fetch tags for Entity Resolution ID mapping workflow: %s",
					aws.ToString(item.WorkflowArn))
			} else {
				for k, v := range tagsResp.Tags {
					tags[k] = v
				}
			}

			resources = append(resources, &EntityResolutionIDMappingWorkflow{
				svc:       svc,
				Name:      item.WorkflowName,
				ARN:       item.WorkflowArn,
				CreatedAt: item.CreatedAt,
				Tags:      tags,
			})
		}
	}

	return resources, nil
}

// EntityResolutionIDMappingWorkflow represents an Entity Resolution ID mapping workflow.
type EntityResolutionIDMappingWorkflow struct {
	svc       EntityResolutionIDMappingWorkflowClient
	Name      *string
	ARN       *string
	CreatedAt *time.Time
	Tags      map[string]string
}

func (r *EntityResolutionIDMappingWorkflow) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteIdMappingWorkflow(ctx, &entityresolution.DeleteIdMappingWorkflowInput{
		WorkflowName: r.Name,
	})
	return err
}

func (r *EntityResolutionIDMappingWorkflow) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *EntityResolutionIDMappingWorkflow) String() string {
	return aws.ToString(r.Name)
}
