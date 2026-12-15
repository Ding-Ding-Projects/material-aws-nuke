package resources

import (
	"context"

	"github.com/aws/aws-sdk-go-v2/service/iotwireless"

	"github.com/ekristen/libnuke/pkg/registry"
	"github.com/ekristen/libnuke/pkg/resource"
	"github.com/ekristen/libnuke/pkg/types"

	"github.com/ekristen/aws-nuke/v3/pkg/nuke"
)

const IoTWirelessGatewayResource = "IoTWirelessGateway"

// IoTWirelessGatewayClient is the interface for the iotwireless operations used by the
// IoTWirelessGateway lister and resource. It exists so the List and Remove paths can be
// exercised with a mock.
type IoTWirelessGatewayClient interface {
	ListWirelessGateways(ctx context.Context, params *iotwireless.ListWirelessGatewaysInput,
		optFns ...func(*iotwireless.Options)) (*iotwireless.ListWirelessGatewaysOutput, error)
	DeleteWirelessGateway(ctx context.Context, params *iotwireless.DeleteWirelessGatewayInput,
		optFns ...func(*iotwireless.Options)) (*iotwireless.DeleteWirelessGatewayOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     IoTWirelessGatewayResource,
		Scope:    nuke.Account,
		Resource: &IoTWirelessGateway{},
		Lister:   &IoTWirelessGatewayLister{},
	})
}

type IoTWirelessGatewayLister struct {
	mockSvc IoTWirelessGatewayClient
}

func (l *IoTWirelessGatewayLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc IoTWirelessGatewayClient
	if l.mockSvc != nil {
		svc = l.mockSvc
	} else {
		svc = iotwireless.NewFromConfig(*opts.Config)
	}

	var resources []resource.Resource

	params := &iotwireless.ListWirelessGatewaysInput{}

	paginator := iotwireless.NewListWirelessGatewaysPaginator(svc, params)

	for paginator.HasMorePages() {
		resp, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for i := range resp.WirelessGatewayList {
			item := &resp.WirelessGatewayList[i]
			resources = append(resources, &IoTWirelessGateway{
				svc:         svc,
				ID:          item.Id,
				Name:        item.Name,
				ARN:         item.Arn,
				Description: item.Description,
			})
		}
	}

	return resources, nil
}

type IoTWirelessGateway struct {
	svc         IoTWirelessGatewayClient
	ID          *string
	Name        *string
	ARN         *string
	Description *string
}

func (r *IoTWirelessGateway) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteWirelessGateway(ctx, &iotwireless.DeleteWirelessGatewayInput{
		Id: r.ID,
	})
	return err
}

func (r *IoTWirelessGateway) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *IoTWirelessGateway) String() string {
	if r.Name != nil {
		return *r.Name
	}
	return *r.ID
}
