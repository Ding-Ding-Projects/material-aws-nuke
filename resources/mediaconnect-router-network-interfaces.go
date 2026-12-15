package resources

import (
	"context"
	"fmt"
	"time"

	"github.com/gotidy/ptr"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/mediaconnect"
	mediaconnecttypes "github.com/aws/aws-sdk-go-v2/service/mediaconnect/types"

	"github.com/ekristen/libnuke/pkg/registry"
	"github.com/ekristen/libnuke/pkg/resource"
	"github.com/ekristen/libnuke/pkg/types"

	"github.com/ekristen/aws-nuke/v3/pkg/nuke"
)

const MediaConnectRouterNetworkInterfaceResource = "MediaConnectRouterNetworkInterface"

// MediaConnectRouterNetworkInterfaceClient is the interface for the mediaconnect operations
// that the MediaConnectRouterNetworkInterface lister and resource use. It exists so the List and Remove paths
// can be exercised with a mock.
type MediaConnectRouterNetworkInterfaceClient interface {
	ListRouterNetworkInterfaces(ctx context.Context,
		params *mediaconnect.ListRouterNetworkInterfacesInput, optFns ...func(*mediaconnect.Options),
	) (*mediaconnect.ListRouterNetworkInterfacesOutput, error)
	DeleteRouterNetworkInterface(ctx context.Context,
		params *mediaconnect.DeleteRouterNetworkInterfaceInput, optFns ...func(*mediaconnect.Options),
	) (*mediaconnect.DeleteRouterNetworkInterfaceOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     MediaConnectRouterNetworkInterfaceResource,
		Scope:    nuke.Account,
		Resource: &MediaConnectRouterNetworkInterface{},
		Lister:   &MediaConnectRouterNetworkInterfaceLister{},
	})
}

type MediaConnectRouterNetworkInterfaceLister struct {
	mockSvc MediaConnectRouterNetworkInterfaceClient
}

// List returns the router network interfaces in the current region. They are global MediaConnect
// resources, so items that report a different region are skipped to avoid listing them twice.
func (l *MediaConnectRouterNetworkInterfaceLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc MediaConnectRouterNetworkInterfaceClient
	if l.mockSvc != nil {
		svc = l.mockSvc
	} else {
		svc = mediaconnect.NewFromConfig(*opts.Config)
	}

	var resources []resource.Resource

	paginator := mediaconnect.NewListRouterNetworkInterfacesPaginator(svc, &mediaconnect.ListRouterNetworkInterfacesInput{
		MaxResults: aws.Int32(100),
	})

	for paginator.HasMorePages() {
		resp, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for i := range resp.RouterNetworkInterfaces {
			item := &resp.RouterNetworkInterfaces[i]
			if item.RegionName != nil && opts.Region != nil && *item.RegionName != opts.Region.Name {
				continue
			}

			newResource := &MediaConnectRouterNetworkInterface{
				svc:                  svc,
				ARN:                  item.Arn,
				ID:                   item.Id,
				Name:                 item.Name,
				State:                string(item.State),
				NetworkInterfaceType: string(item.NetworkInterfaceType),
				RegionName:           item.RegionName,
				CreatedAt:            item.CreatedAt,
			}

			resources = append(resources, newResource)
		}
	}

	return resources, nil
}

type MediaConnectRouterNetworkInterface struct {
	svc                  MediaConnectRouterNetworkInterfaceClient
	ARN                  *string
	ID                   *string
	Name                 *string
	State                string
	NetworkInterfaceType string
	RegionName           *string
	CreatedAt            *time.Time
}

func (r *MediaConnectRouterNetworkInterface) Filter() error {
	if r.State == string(mediaconnecttypes.RouterNetworkInterfaceStateDeleting) {
		return fmt.Errorf("router network interface is already being deleted")
	}

	return nil
}

func (r *MediaConnectRouterNetworkInterface) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteRouterNetworkInterface(ctx, &mediaconnect.DeleteRouterNetworkInterfaceInput{
		Arn: r.ARN,
	})
	return err
}

// DependsOn returns the resource types that must be removed before this one.
func (r *MediaConnectRouterNetworkInterface) DependsOn() []string {
	return []string{
		MediaConnectRouterInputResource,
		MediaConnectRouterOutputResource,
	}
}

func (r *MediaConnectRouterNetworkInterface) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *MediaConnectRouterNetworkInterface) String() string {
	return ptr.ToString(r.Name)
}
