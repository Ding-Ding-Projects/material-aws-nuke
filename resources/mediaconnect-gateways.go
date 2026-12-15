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

const MediaConnectGatewayResource = "MediaConnectGateway"

// MediaConnectGatewayClient is the interface for the mediaconnect operations
// that the MediaConnectGateway lister and resource use. It exists so the List and Remove paths
// can be exercised with a mock.
type MediaConnectGatewayClient interface {
	ListGateways(ctx context.Context,
		params *mediaconnect.ListGatewaysInput, optFns ...func(*mediaconnect.Options),
	) (*mediaconnect.ListGatewaysOutput, error)
	ListTagsForResource(ctx context.Context,
		params *mediaconnect.ListTagsForResourceInput, optFns ...func(*mediaconnect.Options),
	) (*mediaconnect.ListTagsForResourceOutput, error)
	DeleteGateway(ctx context.Context,
		params *mediaconnect.DeleteGatewayInput, optFns ...func(*mediaconnect.Options),
	) (*mediaconnect.DeleteGatewayOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     MediaConnectGatewayResource,
		Scope:    nuke.Account,
		Resource: &MediaConnectGateway{},
		Lister:   &MediaConnectGatewayLister{},
	})
}

type MediaConnectGatewayLister struct {
	mockSvc MediaConnectGatewayClient
}

func (l *MediaConnectGatewayLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc MediaConnectGatewayClient
	if l.mockSvc != nil {
		svc = l.mockSvc
	} else {
		svc = mediaconnect.NewFromConfig(*opts.Config)
	}

	var resources []resource.Resource

	paginator := mediaconnect.NewListGatewaysPaginator(svc, &mediaconnect.ListGatewaysInput{
		MaxResults: aws.Int32(100),
	})

	for paginator.HasMorePages() {
		resp, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for i := range resp.Gateways {
			item := &resp.Gateways[i]
			newResource := &MediaConnectGateway{
				svc:   svc,
				ARN:   item.GatewayArn,
				Name:  item.Name,
				State: string(item.GatewayState),
			}

			if newResource.ARN != nil {
				tagsResp, err := svc.ListTagsForResource(ctx, &mediaconnect.ListTagsForResourceInput{
					ResourceArn: newResource.ARN,
				})
				if err != nil {
					opts.Logger.WithError(err).Warnf("unable to fetch tags for MediaConnectGateway: %s", *newResource.ARN)
				} else {
					newResource.Tags = tagsResp.Tags
				}
			}

			resources = append(resources, newResource)
		}
	}

	return resources, nil
}

type MediaConnectGateway struct {
	svc   MediaConnectGatewayClient
	ARN   *string
	Name  *string
	State string
	Tags  map[string]string
}

func (r *MediaConnectGateway) Filter() error {
	if r.State == string(mediaconnecttypes.GatewayStateDeleting) ||
		r.State == string(mediaconnecttypes.GatewayStateDeleted) {
		return fmt.Errorf("gateway is already being deleted")
	}

	return nil
}

func (r *MediaConnectGateway) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteGateway(ctx, &mediaconnect.DeleteGatewayInput{
		GatewayArn: r.ARN,
	})
	return err
}

// DependsOn returns the resource types that must be removed before this one.
func (r *MediaConnectGateway) DependsOn() []string {
	return []string{
		MediaConnectGatewayInstanceResource,
		MediaConnectBridgeResource,
	}
}

func (r *MediaConnectGateway) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *MediaConnectGateway) String() string {
	return ptr.ToString(r.Name)
}
