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

const EntityResolutionMatchingWorkflowResource = "EntityResolutionMatchingWorkflow"

// EntityResolutionMatchingWorkflowClient is the interface for the entityresolution operations used by the Entity
// Resolution matching workflow lister and resource. It exists so the List and Remove paths can be exercised with
// a mock.
type EntityResolutionMatchingWorkflowClient interface {
	ListMatchingWorkflows(ctx context.Context, params *entityresolution.ListMatchingWorkflowsInput,
		optFns ...func(*entityresolution.Options)) (*entityresolution.ListMatchingWorkflowsOutput, error)
	ListTagsForResource(ctx context.Context, params *entityresolution.ListTagsForResourceInput,
		optFns ...func(*entityresolution.Options)) (*entityresolution.ListTagsForResourceOutput, error)
	DeleteMatchingWorkflow(ctx context.Context, params *entityresolution.DeleteMatchingWorkflowInput,
		optFns ...func(*entityresolution.Options)) (*entityresolution.DeleteMatchingWorkflowOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     EntityResolutionMatchingWorkflowResource,
		Scope:    nuke.Account,
		Resource: &EntityResolutionMatchingWorkflow{},
		Lister:   &EntityResolutionMatchingWorkflowLister{},
	})
}

type EntityResolutionMatchingWorkflowLister struct {
	mockSvc EntityResolutionMatchingWorkflowClient
}

func (l *EntityResolutionMatchingWorkflowLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc EntityResolutionMatchingWorkflowClient
	if l.mockSvc != nil {
		svc = l.mockSvc
	} else {
		svc = entityresolution.NewFromConfig(*opts.Config)
	}

	var resources []resource.Resource

	params := &entityresolution.ListMatchingWorkflowsInput{}
	paginator := entityresolution.NewListMatchingWorkflowsPaginator(svc, params)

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
				opts.Logger.WithError(err).Warnf("unable to fetch tags for Entity Resolution matching workflow: %s",
					aws.ToString(item.WorkflowArn))
			} else {
				for k, v := range tagsResp.Tags {
					tags[k] = v
				}
			}

			resources = append(resources, &EntityResolutionMatchingWorkflow{
				svc:            svc,
				Name:           item.WorkflowName,
				ARN:            item.WorkflowArn,
				ResolutionType: string(item.ResolutionType),
				CreatedAt:      item.CreatedAt,
				Tags:           tags,
			})
		}
	}

	return resources, nil
}

// EntityResolutionMatchingWorkflow represents an Entity Resolution matching workflow.
type EntityResolutionMatchingWorkflow struct {
	svc            EntityResolutionMatchingWorkflowClient
	Name           *string
	ARN            *string
	ResolutionType string
	CreatedAt      *time.Time
	Tags           map[string]string
}

func (r *EntityResolutionMatchingWorkflow) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteMatchingWorkflow(ctx, &entityresolution.DeleteMatchingWorkflowInput{
		WorkflowName: r.Name,
	})
	return err
}

func (r *EntityResolutionMatchingWorkflow) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *EntityResolutionMatchingWorkflow) String() string {
	return aws.ToString(r.Name)
}
