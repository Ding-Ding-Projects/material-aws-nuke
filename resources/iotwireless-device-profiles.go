package resources

import (
	"context"

	"github.com/aws/aws-sdk-go-v2/service/iotwireless"

	"github.com/ekristen/libnuke/pkg/registry"
	"github.com/ekristen/libnuke/pkg/resource"
	"github.com/ekristen/libnuke/pkg/types"

	"github.com/ekristen/aws-nuke/v3/pkg/nuke"
)

const IoTWirelessDeviceProfileResource = "IoTWirelessDeviceProfile"

// IoTWirelessDeviceProfileClient is the interface for the iotwireless operations used by the
// IoTWirelessDeviceProfile lister and resource. It exists so the List and Remove paths can be
// exercised with a mock.
type IoTWirelessDeviceProfileClient interface {
	ListDeviceProfiles(ctx context.Context, params *iotwireless.ListDeviceProfilesInput,
		optFns ...func(*iotwireless.Options)) (*iotwireless.ListDeviceProfilesOutput, error)
	DeleteDeviceProfile(ctx context.Context, params *iotwireless.DeleteDeviceProfileInput,
		optFns ...func(*iotwireless.Options)) (*iotwireless.DeleteDeviceProfileOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     IoTWirelessDeviceProfileResource,
		Scope:    nuke.Account,
		Resource: &IoTWirelessDeviceProfile{},
		Lister:   &IoTWirelessDeviceProfileLister{},
		DependsOn: []string{
			IoTWirelessDeviceResource,
		},
	})
}

type IoTWirelessDeviceProfileLister struct {
	mockSvc IoTWirelessDeviceProfileClient
}

func (l *IoTWirelessDeviceProfileLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc IoTWirelessDeviceProfileClient
	if l.mockSvc != nil {
		svc = l.mockSvc
	} else {
		svc = iotwireless.NewFromConfig(*opts.Config)
	}

	var resources []resource.Resource

	params := &iotwireless.ListDeviceProfilesInput{}

	paginator := iotwireless.NewListDeviceProfilesPaginator(svc, params)

	for paginator.HasMorePages() {
		resp, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for i := range resp.DeviceProfileList {
			item := &resp.DeviceProfileList[i]
			resources = append(resources, &IoTWirelessDeviceProfile{
				svc:  svc,
				ID:   item.Id,
				Name: item.Name,
				ARN:  item.Arn,
			})
		}
	}

	return resources, nil
}

type IoTWirelessDeviceProfile struct {
	svc  IoTWirelessDeviceProfileClient
	ID   *string
	Name *string
	ARN  *string
}

func (r *IoTWirelessDeviceProfile) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteDeviceProfile(ctx, &iotwireless.DeleteDeviceProfileInput{
		Id: r.ID,
	})
	return err
}

func (r *IoTWirelessDeviceProfile) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *IoTWirelessDeviceProfile) String() string {
	if r.Name != nil {
		return *r.Name
	}
	return *r.ID
}
