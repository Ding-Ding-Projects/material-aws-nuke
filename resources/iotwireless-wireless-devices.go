package resources

import (
	"context"

	"github.com/aws/aws-sdk-go-v2/service/iotwireless"

	"github.com/ekristen/libnuke/pkg/registry"
	"github.com/ekristen/libnuke/pkg/resource"
	"github.com/ekristen/libnuke/pkg/types"

	"github.com/ekristen/aws-nuke/v3/pkg/nuke"
)

const IoTWirelessDeviceResource = "IoTWirelessDevice"

// IoTWirelessDeviceClient is the interface for the iotwireless operations used by the
// IoTWirelessDevice lister and resource. It exists so the List and Remove paths can be
// exercised with a mock.
type IoTWirelessDeviceClient interface {
	ListWirelessDevices(ctx context.Context, params *iotwireless.ListWirelessDevicesInput,
		optFns ...func(*iotwireless.Options)) (*iotwireless.ListWirelessDevicesOutput, error)
	DeleteWirelessDevice(ctx context.Context, params *iotwireless.DeleteWirelessDeviceInput,
		optFns ...func(*iotwireless.Options)) (*iotwireless.DeleteWirelessDeviceOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     IoTWirelessDeviceResource,
		Scope:    nuke.Account,
		Resource: &IoTWirelessDevice{},
		Lister:   &IoTWirelessDeviceLister{},
	})
}

type IoTWirelessDeviceLister struct {
	mockSvc IoTWirelessDeviceClient
}

func (l *IoTWirelessDeviceLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc IoTWirelessDeviceClient
	if l.mockSvc != nil {
		svc = l.mockSvc
	} else {
		svc = iotwireless.NewFromConfig(*opts.Config)
	}

	var resources []resource.Resource

	params := &iotwireless.ListWirelessDevicesInput{}

	paginator := iotwireless.NewListWirelessDevicesPaginator(svc, params)

	for paginator.HasMorePages() {
		resp, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for i := range resp.WirelessDeviceList {
			item := &resp.WirelessDeviceList[i]
			resources = append(resources, &IoTWirelessDevice{
				svc:             svc,
				ID:              item.Id,
				Name:            item.Name,
				ARN:             item.Arn,
				Type:            string(item.Type),
				DestinationName: item.DestinationName,
			})
		}
	}

	return resources, nil
}

type IoTWirelessDevice struct {
	svc             IoTWirelessDeviceClient
	ID              *string
	Name            *string
	ARN             *string
	Type            string
	DestinationName *string
}

func (r *IoTWirelessDevice) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteWirelessDevice(ctx, &iotwireless.DeleteWirelessDeviceInput{
		Id: r.ID,
	})
	return err
}

func (r *IoTWirelessDevice) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *IoTWirelessDevice) String() string {
	if r.Name != nil {
		return *r.Name
	}
	return *r.ID
}
