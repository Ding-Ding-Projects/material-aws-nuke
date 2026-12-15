package resources

import (
	"context"

	"github.com/aws/aws-sdk-go-v2/service/chimesdkidentity"

	"github.com/ekristen/libnuke/pkg/registry"
	"github.com/ekristen/libnuke/pkg/resource"
	"github.com/ekristen/libnuke/pkg/types"

	"github.com/ekristen/aws-nuke/v3/pkg/nuke"
)

const ChimeSDKIdentityAppInstanceResource = "ChimeSDKIdentityAppInstance"

// ChimeSDKIdentityAppInstanceClient is the subset of the Chime SDK Identity API used by the app instance lister and resource,
// so both can be exercised with a mock.
type ChimeSDKIdentityAppInstanceClient interface {
	ListAppInstances(ctx context.Context, params *chimesdkidentity.ListAppInstancesInput,
		optFns ...func(*chimesdkidentity.Options)) (*chimesdkidentity.ListAppInstancesOutput, error)
	DeleteAppInstance(ctx context.Context, params *chimesdkidentity.DeleteAppInstanceInput,
		optFns ...func(*chimesdkidentity.Options)) (*chimesdkidentity.DeleteAppInstanceOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     ChimeSDKIdentityAppInstanceResource,
		Scope:    nuke.Account,
		Resource: &ChimeSDKIdentityAppInstance{},
		Lister:   &ChimeSDKIdentityAppInstanceLister{},
	})
}

// ChimeSDKIdentityAppInstanceLister lists Chime SDK app instances. AWS deletes all data that belongs
// to an app instance (its users, bots, administrators and messaging channels) asynchronously when the
// app instance is deleted, so those items have no handlers of their own.
type ChimeSDKIdentityAppInstanceLister struct {
	mockSvc ChimeSDKIdentityAppInstanceClient
}

func (l *ChimeSDKIdentityAppInstanceLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc ChimeSDKIdentityAppInstanceClient
	if l.mockSvc != nil {
		svc = l.mockSvc
	} else {
		svc = chimesdkidentity.NewFromConfig(*opts.Config)
	}

	var resources []resource.Resource

	paginator := chimesdkidentity.NewListAppInstancesPaginator(svc, &chimesdkidentity.ListAppInstancesInput{})

	for paginator.HasMorePages() {
		resp, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for i := range resp.AppInstances {
			item := &resp.AppInstances[i]
			resources = append(resources, &ChimeSDKIdentityAppInstance{
				svc:      svc,
				ARN:      item.AppInstanceArn,
				Name:     item.Name,
				Metadata: item.Metadata,
			})
		}
	}

	return resources, nil
}

type ChimeSDKIdentityAppInstance struct {
	svc      ChimeSDKIdentityAppInstanceClient
	ARN      *string
	Name     *string
	Metadata *string
}

func (r *ChimeSDKIdentityAppInstance) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteAppInstance(ctx, &chimesdkidentity.DeleteAppInstanceInput{
		AppInstanceArn: r.ARN,
	})
	return err
}

func (r *ChimeSDKIdentityAppInstance) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *ChimeSDKIdentityAppInstance) String() string {
	return *r.Name
}
