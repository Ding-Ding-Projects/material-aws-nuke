package resources

import (
	"context"
	"fmt"

	"github.com/gotidy/ptr"

	"github.com/aws/aws-sdk-go-v2/service/greengrassv2"
	greengrassv2types "github.com/aws/aws-sdk-go-v2/service/greengrassv2/types"

	"github.com/ekristen/libnuke/pkg/registry"
	"github.com/ekristen/libnuke/pkg/resource"
	"github.com/ekristen/libnuke/pkg/types"

	"github.com/ekristen/aws-nuke/v3/pkg/nuke"
)

const GreengrassV2ComponentResource = "GreengrassV2Component"

// GreengrassV2ComponentClient is the interface for the greengrassv2 operations used by the
// component version lister and resource. It exists so the List and Remove paths can be
// exercised with a mock.
type GreengrassV2ComponentClient interface {
	ListComponents(ctx context.Context, params *greengrassv2.ListComponentsInput,
		optFns ...func(*greengrassv2.Options)) (*greengrassv2.ListComponentsOutput, error)
	ListComponentVersions(ctx context.Context, params *greengrassv2.ListComponentVersionsInput,
		optFns ...func(*greengrassv2.Options)) (*greengrassv2.ListComponentVersionsOutput, error)
	DeleteComponent(ctx context.Context, params *greengrassv2.DeleteComponentInput,
		optFns ...func(*greengrassv2.Options)) (*greengrassv2.DeleteComponentOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     GreengrassV2ComponentResource,
		Scope:    nuke.Account,
		Resource: &GreengrassV2Component{},
		Lister:   &GreengrassV2ComponentLister{},
	})
}

type GreengrassV2ComponentLister struct {
	mockSvc GreengrassV2ComponentClient
}

func (l *GreengrassV2ComponentLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc GreengrassV2ComponentClient
	if l.mockSvc != nil {
		svc = l.mockSvc
	} else {
		svc = greengrassv2.NewFromConfig(*opts.Config)
	}

	var resources []resource.Resource

	// Only components created in this account (the PRIVATE scope) can be deleted. Each version of a
	// component is its own resource, identified by its version ARN.
	paginator := greengrassv2.NewListComponentsPaginator(svc, &greengrassv2.ListComponentsInput{
		Scope: greengrassv2types.ComponentVisibilityScopePrivate,
	})

	for paginator.HasMorePages() {
		resp, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for _, component := range resp.Components {
			versions := greengrassv2.NewListComponentVersionsPaginator(svc, &greengrassv2.ListComponentVersionsInput{
				Arn: component.Arn,
			})

			for versions.HasMorePages() {
				versionsResp, err := versions.NextPage(ctx)
				if err != nil {
					return nil, err
				}

				for _, item := range versionsResp.ComponentVersions {
					resources = append(resources, &GreengrassV2Component{
						svc:     svc,
						Name:    item.ComponentName,
						Version: item.ComponentVersion,
						ARN:     item.Arn,
					})
				}
			}
		}
	}

	return resources, nil
}

type GreengrassV2Component struct {
	svc     GreengrassV2ComponentClient
	Name    *string
	Version *string
	ARN     *string
}

func (r *GreengrassV2Component) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteComponent(ctx, &greengrassv2.DeleteComponentInput{
		Arn: r.ARN,
	})
	return err
}

func (r *GreengrassV2Component) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *GreengrassV2Component) String() string {
	return fmt.Sprintf("%s:%s", ptr.ToString(r.Name), ptr.ToString(r.Version))
}
