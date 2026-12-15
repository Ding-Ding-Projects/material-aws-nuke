package resources

import (
	"context"

	"github.com/aws/aws-sdk-go-v2/service/iotwireless"

	"github.com/ekristen/libnuke/pkg/registry"
	"github.com/ekristen/libnuke/pkg/resource"
	"github.com/ekristen/libnuke/pkg/types"

	"github.com/ekristen/aws-nuke/v3/pkg/nuke"
)

const IoTWirelessMulticastGroupResource = "IoTWirelessMulticastGroup"

// IoTWirelessMulticastGroupClient is the interface for the iotwireless operations used by the
// IoTWirelessMulticastGroup lister and resource. It exists so the List and Remove paths can be
// exercised with a mock.
type IoTWirelessMulticastGroupClient interface {
	ListMulticastGroups(ctx context.Context, params *iotwireless.ListMulticastGroupsInput,
		optFns ...func(*iotwireless.Options)) (*iotwireless.ListMulticastGroupsOutput, error)
	DeleteMulticastGroup(ctx context.Context, params *iotwireless.DeleteMulticastGroupInput,
		optFns ...func(*iotwireless.Options)) (*iotwireless.DeleteMulticastGroupOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     IoTWirelessMulticastGroupResource,
		Scope:    nuke.Account,
		Resource: &IoTWirelessMulticastGroup{},
		Lister:   &IoTWirelessMulticastGroupLister{},
		DependsOn: []string{
			IoTWirelessFuotaTaskResource,
		},
	})
}

type IoTWirelessMulticastGroupLister struct {
	mockSvc IoTWirelessMulticastGroupClient
}

func (l *IoTWirelessMulticastGroupLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc IoTWirelessMulticastGroupClient
	if l.mockSvc != nil {
		svc = l.mockSvc
	} else {
		svc = iotwireless.NewFromConfig(*opts.Config)
	}

	var resources []resource.Resource

	params := &iotwireless.ListMulticastGroupsInput{}

	paginator := iotwireless.NewListMulticastGroupsPaginator(svc, params)

	for paginator.HasMorePages() {
		resp, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for i := range resp.MulticastGroupList {
			item := &resp.MulticastGroupList[i]
			resources = append(resources, &IoTWirelessMulticastGroup{
				svc:  svc,
				ID:   item.Id,
				Name: item.Name,
				ARN:  item.Arn,
			})
		}
	}

	return resources, nil
}

type IoTWirelessMulticastGroup struct {
	svc  IoTWirelessMulticastGroupClient
	ID   *string
	Name *string
	ARN  *string
}

func (r *IoTWirelessMulticastGroup) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteMulticastGroup(ctx, &iotwireless.DeleteMulticastGroupInput{
		Id: r.ID,
	})
	return err
}

func (r *IoTWirelessMulticastGroup) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *IoTWirelessMulticastGroup) String() string {
	if r.Name != nil {
		return *r.Name
	}
	return *r.ID
}
