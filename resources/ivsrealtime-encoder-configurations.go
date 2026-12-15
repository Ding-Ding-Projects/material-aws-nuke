package resources

import (
	"context"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/ivsrealtime"

	"github.com/ekristen/libnuke/pkg/registry"
	"github.com/ekristen/libnuke/pkg/resource"
	"github.com/ekristen/libnuke/pkg/types"

	"github.com/ekristen/aws-nuke/v3/pkg/nuke"
)

const IVSRealTimeEncoderConfigurationResource = "IVSRealTimeEncoderConfiguration"

// IVSRealTimeEncoderConfigurationClient is the subset of the Amazon IVS Real-Time Streaming API used by the encoder configuration
// lister and resource.
type IVSRealTimeEncoderConfigurationClient interface {
	ListEncoderConfigurations(ctx context.Context, params *ivsrealtime.ListEncoderConfigurationsInput,
		optFns ...func(*ivsrealtime.Options)) (*ivsrealtime.ListEncoderConfigurationsOutput, error)
	DeleteEncoderConfiguration(ctx context.Context, params *ivsrealtime.DeleteEncoderConfigurationInput,
		optFns ...func(*ivsrealtime.Options)) (*ivsrealtime.DeleteEncoderConfigurationOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     IVSRealTimeEncoderConfigurationResource,
		Scope:    nuke.Account,
		Resource: &IVSRealTimeEncoderConfiguration{},
		Lister:   &IVSRealTimeEncoderConfigurationLister{},
		// An encoder configuration cannot be deleted while a composition uses it.
		DependsOn: []string{
			IVSRealTimeCompositionResource,
		},
	})
}

type IVSRealTimeEncoderConfigurationLister struct {
	mockSvc IVSRealTimeEncoderConfigurationClient
}

func (l *IVSRealTimeEncoderConfigurationLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc IVSRealTimeEncoderConfigurationClient
	if l.mockSvc != nil {
		svc = l.mockSvc
	} else {
		svc = ivsrealtime.NewFromConfig(*opts.Config)
	}

	var resources []resource.Resource

	paginator := ivsrealtime.NewListEncoderConfigurationsPaginator(svc, &ivsrealtime.ListEncoderConfigurationsInput{
		MaxResults: aws.Int32(100),
	})

	for paginator.HasMorePages() {
		resp, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for _, item := range resp.EncoderConfigurations {
			resources = append(resources, &IVSRealTimeEncoderConfiguration{
				svc:  svc,
				ARN:  item.Arn,
				Name: item.Name,
				Tags: item.Tags,
			})
		}
	}

	return resources, nil
}

type IVSRealTimeEncoderConfiguration struct {
	svc  IVSRealTimeEncoderConfigurationClient
	ARN  *string
	Name *string
	Tags map[string]string
}

func (r *IVSRealTimeEncoderConfiguration) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteEncoderConfiguration(ctx, &ivsrealtime.DeleteEncoderConfigurationInput{
		Arn: r.ARN,
	})
	return err
}

func (r *IVSRealTimeEncoderConfiguration) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *IVSRealTimeEncoderConfiguration) String() string {
	if r.Name != nil && *r.Name != "" {
		return *r.Name
	}
	return *r.ARN
}
