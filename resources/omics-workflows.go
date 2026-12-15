package resources

import (
	"context"
	"fmt"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/omics"
	omicstypes "github.com/aws/aws-sdk-go-v2/service/omics/types"

	"github.com/ekristen/libnuke/pkg/registry"
	"github.com/ekristen/libnuke/pkg/resource"
	"github.com/ekristen/libnuke/pkg/types"

	"github.com/ekristen/aws-nuke/v3/pkg/nuke"
)

const OmicsWorkflowResource = "OmicsWorkflow"

// OmicsWorkflowClient is the subset of the HealthOmics API used by the workflow lister and resource.
type OmicsWorkflowClient interface {
	ListWorkflows(ctx context.Context, params *omics.ListWorkflowsInput,
		optFns ...func(*omics.Options)) (*omics.ListWorkflowsOutput, error)
	DeleteWorkflow(ctx context.Context, params *omics.DeleteWorkflowInput,
		optFns ...func(*omics.Options)) (*omics.DeleteWorkflowOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     OmicsWorkflowResource,
		Scope:    nuke.Account,
		Resource: &OmicsWorkflow{},
		Lister:   &OmicsWorkflowLister{},
	})
}

type OmicsWorkflowLister struct {
	mockSvc OmicsWorkflowClient
}

// List returns the account's private workflows. Ready2Run workflows are provided by AWS and are
// not requested.
func (l *OmicsWorkflowLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc OmicsWorkflowClient
	if l.mockSvc != nil {
		svc = l.mockSvc
	} else {
		svc = omics.NewFromConfig(*opts.Config)
	}

	var resources []resource.Resource

	paginator := omics.NewListWorkflowsPaginator(svc, &omics.ListWorkflowsInput{
		Type:       omicstypes.WorkflowTypePrivate,
		MaxResults: aws.Int32(100),
	})

	for paginator.HasMorePages() {
		resp, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for _, wf := range resp.Items {
			resources = append(resources, &OmicsWorkflow{
				svc:          svc,
				ID:           wf.Id,
				Name:         wf.Name,
				ARN:          wf.Arn,
				Type:         string(wf.Type),
				Status:       string(wf.Status),
				CreationTime: wf.CreationTime,
			})
		}
	}

	return resources, nil
}

type OmicsWorkflow struct {
	svc          OmicsWorkflowClient
	ID           *string
	Name         *string
	ARN          *string
	Type         string
	Status       string
	CreationTime *time.Time
}

// Filter skips workflows that are not private, which AWS provides and which cannot be deleted, and
// workflows that are already deleted.
func (r *OmicsWorkflow) Filter() error {
	if r.Type != "" && r.Type != string(omicstypes.WorkflowTypePrivate) {
		return fmt.Errorf("cannot delete %s workflow", r.Type)
	}
	if r.Status == string(omicstypes.WorkflowStatusDeleted) {
		return fmt.Errorf("already deleted")
	}
	return nil
}

func (r *OmicsWorkflow) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteWorkflow(ctx, &omics.DeleteWorkflowInput{
		Id: r.ID,
	})
	return err
}

func (r *OmicsWorkflow) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *OmicsWorkflow) String() string {
	if r.Name != nil && *r.Name != "" {
		return *r.Name
	}
	return *r.ID
}
