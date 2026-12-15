package resources

import (
	"context"
	"time"

	"github.com/aws/aws-sdk-go-v2/service/workspacesthinclient"

	"github.com/ekristen/libnuke/pkg/registry"
	"github.com/ekristen/libnuke/pkg/resource"
	"github.com/ekristen/libnuke/pkg/types"

	"github.com/ekristen/aws-nuke/v3/pkg/nuke"
)

const WorkSpacesThinClientEnvironmentResource = "WorkSpacesThinClientEnvironment"

// WorkSpacesThinClientEnvironmentClient is the subset of the WorkSpaces Thin Client API used by
// the environment lister and resource, so both can be exercised with a mock.
type WorkSpacesThinClientEnvironmentClient interface {
	ListEnvironments(ctx context.Context, params *workspacesthinclient.ListEnvironmentsInput,
		optFns ...func(*workspacesthinclient.Options)) (*workspacesthinclient.ListEnvironmentsOutput, error)
	DeleteEnvironment(ctx context.Context, params *workspacesthinclient.DeleteEnvironmentInput,
		optFns ...func(*workspacesthinclient.Options)) (*workspacesthinclient.DeleteEnvironmentOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     WorkSpacesThinClientEnvironmentResource,
		Scope:    nuke.Account,
		Resource: &WorkSpacesThinClientEnvironment{},
		Lister:   &WorkSpacesThinClientEnvironmentLister{},
		// Devices are registered to an environment, so they are removed first.
		DependsOn: []string{
			WorkSpacesThinClientDeviceResource,
		},
	})
}

type WorkSpacesThinClientEnvironmentLister struct {
	mockSvc WorkSpacesThinClientEnvironmentClient
}

func (l *WorkSpacesThinClientEnvironmentLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc WorkSpacesThinClientEnvironmentClient
	if l.mockSvc != nil {
		svc = l.mockSvc
	} else {
		svc = workspacesthinclient.NewFromConfig(*opts.Config)
	}

	var resources []resource.Resource

	paginator := workspacesthinclient.NewListEnvironmentsPaginator(svc, &workspacesthinclient.ListEnvironmentsInput{})

	for paginator.HasMorePages() {
		resp, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for i := range resp.Environments {
			env := &resp.Environments[i]
			resources = append(resources, &WorkSpacesThinClientEnvironment{
				svc:         svc,
				ID:          env.Id,
				Name:        env.Name,
				ARN:         env.Arn,
				DesktopArn:  env.DesktopArn,
				DesktopType: string(env.DesktopType),
				CreatedAt:   env.CreatedAt,
			})
		}
	}

	return resources, nil
}

type WorkSpacesThinClientEnvironment struct {
	svc         WorkSpacesThinClientEnvironmentClient
	ID          *string
	Name        *string
	ARN         *string
	DesktopArn  *string
	DesktopType string
	CreatedAt   *time.Time
}

func (r *WorkSpacesThinClientEnvironment) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteEnvironment(ctx, &workspacesthinclient.DeleteEnvironmentInput{
		Id: r.ID,
	})
	return err
}

func (r *WorkSpacesThinClientEnvironment) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *WorkSpacesThinClientEnvironment) String() string {
	if r.Name != nil && *r.Name != "" {
		return *r.Name
	}
	return *r.ID
}
