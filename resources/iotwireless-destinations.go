package resources

import (
	"context"

	"github.com/aws/aws-sdk-go-v2/service/iotwireless"

	"github.com/ekristen/libnuke/pkg/registry"
	"github.com/ekristen/libnuke/pkg/resource"
	"github.com/ekristen/libnuke/pkg/types"

	"github.com/ekristen/aws-nuke/v3/pkg/nuke"
)

const IoTWirelessDestinationResource = "IoTWirelessDestination"

// IoTWirelessDestinationClient is the interface for the iotwireless operations used by the
// IoTWirelessDestination lister and resource. It exists so the List and Remove paths can be
// exercised with a mock.
type IoTWirelessDestinationClient interface {
	ListDestinations(ctx context.Context, params *iotwireless.ListDestinationsInput,
		optFns ...func(*iotwireless.Options)) (*iotwireless.ListDestinationsOutput, error)
	DeleteDestination(ctx context.Context, params *iotwireless.DeleteDestinationInput,
		optFns ...func(*iotwireless.Options)) (*iotwireless.DeleteDestinationOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     IoTWirelessDestinationResource,
		Scope:    nuke.Account,
		Resource: &IoTWirelessDestination{},
		Lister:   &IoTWirelessDestinationLister{},
		DependsOn: []string{
			IoTWirelessDeviceResource,
			IoTWirelessDeviceImportTaskResource,
		},
	})
}

type IoTWirelessDestinationLister struct {
	mockSvc IoTWirelessDestinationClient
}

func (l *IoTWirelessDestinationLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc IoTWirelessDestinationClient
	if l.mockSvc != nil {
		svc = l.mockSvc
	} else {
		svc = iotwireless.NewFromConfig(*opts.Config)
	}

	var resources []resource.Resource

	params := &iotwireless.ListDestinationsInput{}

	paginator := iotwireless.NewListDestinationsPaginator(svc, params)

	for paginator.HasMorePages() {
		resp, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for i := range resp.DestinationList {
			item := &resp.DestinationList[i]
			resources = append(resources, &IoTWirelessDestination{
				svc:            svc,
				Name:           item.Name,
				ARN:            item.Arn,
				Expression:     item.Expression,
				ExpressionType: string(item.ExpressionType),
				RoleARN:        item.RoleArn,
				Description:    item.Description,
			})
		}
	}

	return resources, nil
}

type IoTWirelessDestination struct {
	svc            IoTWirelessDestinationClient
	Name           *string
	ARN            *string
	Expression     *string
	ExpressionType string
	RoleARN        *string
	Description    *string
}

func (r *IoTWirelessDestination) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteDestination(ctx, &iotwireless.DeleteDestinationInput{
		Name: r.Name,
	})
	return err
}

func (r *IoTWirelessDestination) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *IoTWirelessDestination) String() string {
	return *r.Name
}
