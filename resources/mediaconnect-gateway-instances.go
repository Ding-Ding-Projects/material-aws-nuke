package resources

import (
	"context"
	"fmt"

	"github.com/gotidy/ptr"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/mediaconnect"
	mediaconnecttypes "github.com/aws/aws-sdk-go-v2/service/mediaconnect/types"

	"github.com/ekristen/libnuke/pkg/registry"
	"github.com/ekristen/libnuke/pkg/resource"
	"github.com/ekristen/libnuke/pkg/types"

	"github.com/ekristen/aws-nuke/v3/pkg/nuke"
)

const MediaConnectGatewayInstanceResource = "MediaConnectGatewayInstance"

// MediaConnectGatewayInstanceClient is the interface for the mediaconnect operations
// that the MediaConnectGatewayInstance lister and resource use. It exists so the List and Remove paths
// can be exercised with a mock.
type MediaConnectGatewayInstanceClient interface {
	ListGatewayInstances(ctx context.Context,
		params *mediaconnect.ListGatewayInstancesInput, optFns ...func(*mediaconnect.Options),
	) (*mediaconnect.ListGatewayInstancesOutput, error)
	DeregisterGatewayInstance(ctx context.Context,
		params *mediaconnect.DeregisterGatewayInstanceInput, optFns ...func(*mediaconnect.Options),
	) (*mediaconnect.DeregisterGatewayInstanceOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     MediaConnectGatewayInstanceResource,
		Scope:    nuke.Account,
		Resource: &MediaConnectGatewayInstance{},
		Lister:   &MediaConnectGatewayInstanceLister{},
	})
}

type MediaConnectGatewayInstanceLister struct {
	mockSvc MediaConnectGatewayInstanceClient
}

// List returns the gateway instances. Removal deregisters the instance with Force set, because the
// bridges that run on it are removed by aws-nuke as well.
func (l *MediaConnectGatewayInstanceLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc MediaConnectGatewayInstanceClient
	if l.mockSvc != nil {
		svc = l.mockSvc
	} else {
		svc = mediaconnect.NewFromConfig(*opts.Config)
	}

	var resources []resource.Resource

	paginator := mediaconnect.NewListGatewayInstancesPaginator(svc, &mediaconnect.ListGatewayInstancesInput{
		MaxResults: aws.Int32(100),
	})

	for paginator.HasMorePages() {
		resp, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for i := range resp.Instances {
			item := &resp.Instances[i]
			newResource := &MediaConnectGatewayInstance{
				svc:        svc,
				ARN:        item.GatewayInstanceArn,
				InstanceID: item.InstanceId,
				GatewayARN: item.GatewayArn,
				State:      string(item.InstanceState),
			}

			resources = append(resources, newResource)
		}
	}

	return resources, nil
}

type MediaConnectGatewayInstance struct {
	svc        MediaConnectGatewayInstanceClient
	ARN        *string
	InstanceID *string
	GatewayARN *string
	State      string
}

func (r *MediaConnectGatewayInstance) Filter() error {
	if r.State == string(mediaconnecttypes.InstanceStateDeregistering) ||
		r.State == string(mediaconnecttypes.InstanceStateDeregistered) {
		return fmt.Errorf("gateway instance is already being deregistered")
	}

	return nil
}

func (r *MediaConnectGatewayInstance) Remove(ctx context.Context) error {
	_, err := r.svc.DeregisterGatewayInstance(ctx, &mediaconnect.DeregisterGatewayInstanceInput{
		GatewayInstanceArn: r.ARN,
		Force:              aws.Bool(true),
	})
	return err
}

// DependsOn returns the resource types that must be removed before this one.
func (r *MediaConnectGatewayInstance) DependsOn() []string {
	return []string{
		MediaConnectBridgeResource,
	}
}

func (r *MediaConnectGatewayInstance) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *MediaConnectGatewayInstance) String() string {
	return ptr.ToString(r.InstanceID)
}
