package resources

import (
	"context"
	"time"

	"github.com/aws/aws-sdk-go-v2/service/greengrassv2"

	"github.com/ekristen/libnuke/pkg/registry"
	"github.com/ekristen/libnuke/pkg/resource"
	"github.com/ekristen/libnuke/pkg/types"

	"github.com/ekristen/aws-nuke/v3/pkg/nuke"
)

const GreengrassV2CoreDeviceResource = "GreengrassV2CoreDevice"

// GreengrassV2CoreDeviceClient is the interface for the greengrassv2 operations used by the
// GreengrassV2CoreDevice lister and resource. It exists so the List and Remove paths can be
// exercised with a mock.
type GreengrassV2CoreDeviceClient interface {
	ListCoreDevices(ctx context.Context, params *greengrassv2.ListCoreDevicesInput,
		optFns ...func(*greengrassv2.Options)) (*greengrassv2.ListCoreDevicesOutput, error)
	DeleteCoreDevice(ctx context.Context, params *greengrassv2.DeleteCoreDeviceInput,
		optFns ...func(*greengrassv2.Options)) (*greengrassv2.DeleteCoreDeviceOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     GreengrassV2CoreDeviceResource,
		Scope:    nuke.Account,
		Resource: &GreengrassV2CoreDevice{},
		Lister:   &GreengrassV2CoreDeviceLister{},
	})
}

type GreengrassV2CoreDeviceLister struct {
	mockSvc GreengrassV2CoreDeviceClient
}

func (l *GreengrassV2CoreDeviceLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc GreengrassV2CoreDeviceClient
	if l.mockSvc != nil {
		svc = l.mockSvc
	} else {
		svc = greengrassv2.NewFromConfig(*opts.Config)
	}

	var resources []resource.Resource

	params := &greengrassv2.ListCoreDevicesInput{}

	paginator := greengrassv2.NewListCoreDevicesPaginator(svc, params)

	for paginator.HasMorePages() {
		resp, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for i := range resp.CoreDevices {
			item := &resp.CoreDevices[i]
			resources = append(resources, &GreengrassV2CoreDevice{
				svc:              svc,
				Name:             item.CoreDeviceThingName,
				Status:           string(item.Status),
				Platform:         item.Platform,
				Architecture:     item.Architecture,
				Runtime:          item.Runtime,
				LastStatusUpdate: item.LastStatusUpdateTimestamp,
			})
		}
	}

	return resources, nil
}

type GreengrassV2CoreDevice struct {
	svc              GreengrassV2CoreDeviceClient
	Name             *string
	Status           string
	Platform         *string
	Architecture     *string
	Runtime          *string
	LastStatusUpdate *time.Time
}

func (r *GreengrassV2CoreDevice) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteCoreDevice(ctx, &greengrassv2.DeleteCoreDeviceInput{
		CoreDeviceThingName: r.Name,
	})
	return err
}

func (r *GreengrassV2CoreDevice) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *GreengrassV2CoreDevice) String() string {
	return *r.Name
}
