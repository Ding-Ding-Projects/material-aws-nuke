package resources

import (
	"context"
	"time"

	"github.com/aws/aws-sdk-go-v2/service/greengrassv2"
	greengrassv2types "github.com/aws/aws-sdk-go-v2/service/greengrassv2/types"

	"github.com/ekristen/libnuke/pkg/registry"
	"github.com/ekristen/libnuke/pkg/resource"
	"github.com/ekristen/libnuke/pkg/types"

	"github.com/ekristen/aws-nuke/v3/pkg/nuke"
)

const GreengrassV2DeploymentResource = "GreengrassV2Deployment"

// GreengrassV2DeploymentClient is the interface for the greengrassv2 operations used by the
// GreengrassV2Deployment lister and resource. It exists so the List and Remove paths can be
// exercised with a mock.
type GreengrassV2DeploymentClient interface {
	ListDeployments(ctx context.Context, params *greengrassv2.ListDeploymentsInput,
		optFns ...func(*greengrassv2.Options)) (*greengrassv2.ListDeploymentsOutput, error)
	CancelDeployment(ctx context.Context, params *greengrassv2.CancelDeploymentInput,
		optFns ...func(*greengrassv2.Options)) (*greengrassv2.CancelDeploymentOutput, error)
	DeleteDeployment(ctx context.Context, params *greengrassv2.DeleteDeploymentInput,
		optFns ...func(*greengrassv2.Options)) (*greengrassv2.DeleteDeploymentOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     GreengrassV2DeploymentResource,
		Scope:    nuke.Account,
		Resource: &GreengrassV2Deployment{},
		Lister:   &GreengrassV2DeploymentLister{},
	})
}

type GreengrassV2DeploymentLister struct {
	mockSvc GreengrassV2DeploymentClient
}

func (l *GreengrassV2DeploymentLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc GreengrassV2DeploymentClient
	if l.mockSvc != nil {
		svc = l.mockSvc
	} else {
		svc = greengrassv2.NewFromConfig(*opts.Config)
	}

	var resources []resource.Resource

	params := &greengrassv2.ListDeploymentsInput{
		HistoryFilter: greengrassv2types.DeploymentHistoryFilterAll,
	}

	paginator := greengrassv2.NewListDeploymentsPaginator(svc, params)

	for paginator.HasMorePages() {
		resp, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for i := range resp.Deployments {
			item := &resp.Deployments[i]
			resources = append(resources, &GreengrassV2Deployment{
				svc:        svc,
				ID:         item.DeploymentId,
				Name:       item.DeploymentName,
				Status:     string(item.DeploymentStatus),
				TargetARN:  item.TargetArn,
				RevisionID: item.RevisionId,
				CreatedAt:  item.CreationTimestamp,
			})
		}
	}

	return resources, nil
}

type GreengrassV2Deployment struct {
	svc        GreengrassV2DeploymentClient
	ID         *string
	Name       *string
	Status     string
	TargetARN  *string
	RevisionID *string
	CreatedAt  *time.Time
}

func (r *GreengrassV2Deployment) Remove(ctx context.Context) error {
	// An active deployment must be canceled before it can be deleted.
	if r.Status == string(greengrassv2types.DeploymentStatusActive) {
		if _, err := r.svc.CancelDeployment(ctx, &greengrassv2.CancelDeploymentInput{
			DeploymentId: r.ID,
		}); err != nil {
			return err
		}
		r.Status = string(greengrassv2types.DeploymentStatusCanceled)
	}

	_, err := r.svc.DeleteDeployment(ctx, &greengrassv2.DeleteDeploymentInput{
		DeploymentId: r.ID,
	})
	return err
}

func (r *GreengrassV2Deployment) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *GreengrassV2Deployment) String() string {
	return *r.ID
}
