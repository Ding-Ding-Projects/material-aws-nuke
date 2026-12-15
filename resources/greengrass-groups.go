package resources

import (
	"context"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/greengrass"

	"github.com/ekristen/libnuke/pkg/registry"
	"github.com/ekristen/libnuke/pkg/resource"
	"github.com/ekristen/libnuke/pkg/types"

	"github.com/ekristen/aws-nuke/v3/pkg/nuke"
)

const GreengrassGroupResource = "GreengrassGroup"

// GreengrassGroupClient is the interface for the greengrass operations used by the
// GreengrassGroup lister and resource. It exists so the List and Remove paths can be
// exercised with a mock.
type GreengrassGroupClient interface {
	ListGroups(ctx context.Context, params *greengrass.ListGroupsInput,
		optFns ...func(*greengrass.Options)) (*greengrass.ListGroupsOutput, error)
	ResetDeployments(ctx context.Context, params *greengrass.ResetDeploymentsInput,
		optFns ...func(*greengrass.Options)) (*greengrass.ResetDeploymentsOutput, error)
	DeleteGroup(ctx context.Context, params *greengrass.DeleteGroupInput,
		optFns ...func(*greengrass.Options)) (*greengrass.DeleteGroupOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     GreengrassGroupResource,
		Scope:    nuke.Account,
		Resource: &GreengrassGroup{},
		Lister:   &GreengrassGroupLister{},
	})
}

type GreengrassGroupLister struct {
	mockSvc GreengrassGroupClient
}

func (l *GreengrassGroupLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc GreengrassGroupClient
	if l.mockSvc != nil {
		svc = l.mockSvc
	} else {
		svc = greengrass.NewFromConfig(*opts.Config)
	}

	var resources []resource.Resource

	params := &greengrass.ListGroupsInput{}

	for {
		resp, err := svc.ListGroups(ctx, params)
		if err != nil {
			return nil, err
		}

		for i := range resp.Groups {
			item := &resp.Groups[i]
			resources = append(resources, &GreengrassGroup{
				svc:           svc,
				ID:            item.Id,
				Name:          item.Name,
				ARN:           item.Arn,
				LatestVersion: item.LatestVersion,
				CreatedAt:     item.CreationTimestamp,
			})
		}

		if resp.NextToken == nil || *resp.NextToken == "" {
			break
		}
		params.NextToken = resp.NextToken
	}

	return resources, nil
}

type GreengrassGroup struct {
	svc           GreengrassGroupClient
	ID            *string
	Name          *string
	ARN           *string
	LatestVersion *string
	CreatedAt     *string
}

func (r *GreengrassGroup) Remove(ctx context.Context) error {
	// A group that has been deployed cannot be deleted until its deployments are reset. A group
	// with no version has never been deployed, so the reset is skipped for it. The reset itself
	// fails for a group that has a version but was never deployed; that is not a removal error, so
	// any real problem is left for DeleteGroup to report.
	if r.LatestVersion != nil {
		_, _ = r.svc.ResetDeployments(ctx, &greengrass.ResetDeploymentsInput{
			GroupId: r.ID,
			Force:   aws.Bool(true),
		})
	}

	_, err := r.svc.DeleteGroup(ctx, &greengrass.DeleteGroupInput{
		GroupId: r.ID,
	})
	return err
}

func (r *GreengrassGroup) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *GreengrassGroup) String() string {
	if r.Name != nil {
		return *r.Name
	}
	return *r.ID
}
