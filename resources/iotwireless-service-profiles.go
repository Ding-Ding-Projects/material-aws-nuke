package resources

import (
	"context"

	"github.com/aws/aws-sdk-go-v2/service/iotwireless"

	"github.com/ekristen/libnuke/pkg/registry"
	"github.com/ekristen/libnuke/pkg/resource"
	"github.com/ekristen/libnuke/pkg/types"

	"github.com/ekristen/aws-nuke/v3/pkg/nuke"
)

const IoTWirelessServiceProfileResource = "IoTWirelessServiceProfile"

// IoTWirelessServiceProfileClient is the interface for the iotwireless operations used by the
// IoTWirelessServiceProfile lister and resource. It exists so the List and Remove paths can be
// exercised with a mock.
type IoTWirelessServiceProfileClient interface {
	ListServiceProfiles(ctx context.Context, params *iotwireless.ListServiceProfilesInput,
		optFns ...func(*iotwireless.Options)) (*iotwireless.ListServiceProfilesOutput, error)
	DeleteServiceProfile(ctx context.Context, params *iotwireless.DeleteServiceProfileInput,
		optFns ...func(*iotwireless.Options)) (*iotwireless.DeleteServiceProfileOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     IoTWirelessServiceProfileResource,
		Scope:    nuke.Account,
		Resource: &IoTWirelessServiceProfile{},
		Lister:   &IoTWirelessServiceProfileLister{},
		DependsOn: []string{
			IoTWirelessDeviceResource,
		},
	})
}

type IoTWirelessServiceProfileLister struct {
	mockSvc IoTWirelessServiceProfileClient
}

func (l *IoTWirelessServiceProfileLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc IoTWirelessServiceProfileClient
	if l.mockSvc != nil {
		svc = l.mockSvc
	} else {
		svc = iotwireless.NewFromConfig(*opts.Config)
	}

	var resources []resource.Resource

	params := &iotwireless.ListServiceProfilesInput{}

	paginator := iotwireless.NewListServiceProfilesPaginator(svc, params)

	for paginator.HasMorePages() {
		resp, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for i := range resp.ServiceProfileList {
			item := &resp.ServiceProfileList[i]
			resources = append(resources, &IoTWirelessServiceProfile{
				svc:  svc,
				ID:   item.Id,
				Name: item.Name,
				ARN:  item.Arn,
			})
		}
	}

	return resources, nil
}

type IoTWirelessServiceProfile struct {
	svc  IoTWirelessServiceProfileClient
	ID   *string
	Name *string
	ARN  *string
}

func (r *IoTWirelessServiceProfile) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteServiceProfile(ctx, &iotwireless.DeleteServiceProfileInput{
		Id: r.ID,
	})
	return err
}

func (r *IoTWirelessServiceProfile) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *IoTWirelessServiceProfile) String() string {
	if r.Name != nil {
		return *r.Name
	}
	return *r.ID
}
