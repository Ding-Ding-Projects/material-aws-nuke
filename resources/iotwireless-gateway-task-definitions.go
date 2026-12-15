package resources

import (
	"context"

	"github.com/aws/aws-sdk-go-v2/service/iotwireless"

	"github.com/ekristen/libnuke/pkg/registry"
	"github.com/ekristen/libnuke/pkg/resource"
	"github.com/ekristen/libnuke/pkg/types"

	"github.com/ekristen/aws-nuke/v3/pkg/nuke"
)

const IoTWirelessGatewayTaskDefinitionResource = "IoTWirelessGatewayTaskDefinition"

// IoTWirelessGatewayTaskDefinitionClient is the interface for the iotwireless operations used by the
// IoTWirelessGatewayTaskDefinition lister and resource. It exists so the List and Remove paths can be
// exercised with a mock.
type IoTWirelessGatewayTaskDefinitionClient interface {
	ListWirelessGatewayTaskDefinitions(ctx context.Context, params *iotwireless.ListWirelessGatewayTaskDefinitionsInput,
		optFns ...func(*iotwireless.Options)) (*iotwireless.ListWirelessGatewayTaskDefinitionsOutput, error)
	DeleteWirelessGatewayTaskDefinition(ctx context.Context, params *iotwireless.DeleteWirelessGatewayTaskDefinitionInput,
		optFns ...func(*iotwireless.Options)) (*iotwireless.DeleteWirelessGatewayTaskDefinitionOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     IoTWirelessGatewayTaskDefinitionResource,
		Scope:    nuke.Account,
		Resource: &IoTWirelessGatewayTaskDefinition{},
		Lister:   &IoTWirelessGatewayTaskDefinitionLister{},
	})
}

type IoTWirelessGatewayTaskDefinitionLister struct {
	mockSvc IoTWirelessGatewayTaskDefinitionClient
}

func (l *IoTWirelessGatewayTaskDefinitionLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc IoTWirelessGatewayTaskDefinitionClient
	if l.mockSvc != nil {
		svc = l.mockSvc
	} else {
		svc = iotwireless.NewFromConfig(*opts.Config)
	}

	var resources []resource.Resource

	params := &iotwireless.ListWirelessGatewayTaskDefinitionsInput{}

	for {
		resp, err := svc.ListWirelessGatewayTaskDefinitions(ctx, params)
		if err != nil {
			return nil, err
		}

		for i := range resp.TaskDefinitions {
			item := &resp.TaskDefinitions[i]
			resources = append(resources, &IoTWirelessGatewayTaskDefinition{
				svc: svc,
				ID:  item.Id,
				ARN: item.Arn,
			})
		}

		if resp.NextToken == nil || *resp.NextToken == "" {
			break
		}
		params.NextToken = resp.NextToken
	}

	return resources, nil
}

type IoTWirelessGatewayTaskDefinition struct {
	svc IoTWirelessGatewayTaskDefinitionClient
	ID  *string
	ARN *string
}

func (r *IoTWirelessGatewayTaskDefinition) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteWirelessGatewayTaskDefinition(ctx, &iotwireless.DeleteWirelessGatewayTaskDefinitionInput{
		Id: r.ID,
	})
	return err
}

func (r *IoTWirelessGatewayTaskDefinition) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *IoTWirelessGatewayTaskDefinition) String() string {
	return *r.ID
}
