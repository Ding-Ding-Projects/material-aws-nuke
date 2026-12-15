package resources

import (
	"context"

	"github.com/aws/aws-sdk-go-v2/service/iotwireless"

	"github.com/ekristen/libnuke/pkg/registry"
	"github.com/ekristen/libnuke/pkg/resource"
	"github.com/ekristen/libnuke/pkg/types"

	"github.com/ekristen/aws-nuke/v3/pkg/nuke"
)

const IoTWirelessNetworkAnalyzerConfigurationResource = "IoTWirelessNetworkAnalyzerConfiguration"

// IoTWirelessNetworkAnalyzerConfigurationClient is the interface for the iotwireless operations used by the
// IoTWirelessNetworkAnalyzerConfiguration lister and resource. It exists so the List and Remove paths can be
// exercised with a mock.
type IoTWirelessNetworkAnalyzerConfigurationClient interface {
	ListNetworkAnalyzerConfigurations(ctx context.Context, params *iotwireless.ListNetworkAnalyzerConfigurationsInput,
		optFns ...func(*iotwireless.Options)) (*iotwireless.ListNetworkAnalyzerConfigurationsOutput, error)
	DeleteNetworkAnalyzerConfiguration(ctx context.Context, params *iotwireless.DeleteNetworkAnalyzerConfigurationInput,
		optFns ...func(*iotwireless.Options)) (*iotwireless.DeleteNetworkAnalyzerConfigurationOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     IoTWirelessNetworkAnalyzerConfigurationResource,
		Scope:    nuke.Account,
		Resource: &IoTWirelessNetworkAnalyzerConfiguration{},
		Lister:   &IoTWirelessNetworkAnalyzerConfigurationLister{},
	})
}

type IoTWirelessNetworkAnalyzerConfigurationLister struct {
	mockSvc IoTWirelessNetworkAnalyzerConfigurationClient
}

func (l *IoTWirelessNetworkAnalyzerConfigurationLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc IoTWirelessNetworkAnalyzerConfigurationClient
	if l.mockSvc != nil {
		svc = l.mockSvc
	} else {
		svc = iotwireless.NewFromConfig(*opts.Config)
	}

	var resources []resource.Resource

	params := &iotwireless.ListNetworkAnalyzerConfigurationsInput{}

	paginator := iotwireless.NewListNetworkAnalyzerConfigurationsPaginator(svc, params)

	for paginator.HasMorePages() {
		resp, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for i := range resp.NetworkAnalyzerConfigurationList {
			item := &resp.NetworkAnalyzerConfigurationList[i]
			resources = append(resources, &IoTWirelessNetworkAnalyzerConfiguration{
				svc:  svc,
				Name: item.Name,
				ARN:  item.Arn,
			})
		}
	}

	return resources, nil
}

type IoTWirelessNetworkAnalyzerConfiguration struct {
	svc  IoTWirelessNetworkAnalyzerConfigurationClient
	Name *string
	ARN  *string
}

func (r *IoTWirelessNetworkAnalyzerConfiguration) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteNetworkAnalyzerConfiguration(ctx, &iotwireless.DeleteNetworkAnalyzerConfigurationInput{
		ConfigurationName: r.Name,
	})
	return err
}

func (r *IoTWirelessNetworkAnalyzerConfiguration) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *IoTWirelessNetworkAnalyzerConfiguration) String() string {
	return *r.Name
}
