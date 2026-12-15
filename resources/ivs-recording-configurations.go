package resources

import (
	"context"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/ivs"

	"github.com/ekristen/libnuke/pkg/registry"
	"github.com/ekristen/libnuke/pkg/resource"
	"github.com/ekristen/libnuke/pkg/types"

	"github.com/ekristen/aws-nuke/v3/pkg/nuke"
)

const IVSRecordingConfigurationResource = "IVSRecordingConfiguration"

// IVSRecordingConfigurationClient is the subset of the Amazon IVS API used by the recording configuration lister and resource.
type IVSRecordingConfigurationClient interface {
	ListRecordingConfigurations(ctx context.Context, params *ivs.ListRecordingConfigurationsInput,
		optFns ...func(*ivs.Options)) (*ivs.ListRecordingConfigurationsOutput, error)
	DeleteRecordingConfiguration(ctx context.Context, params *ivs.DeleteRecordingConfigurationInput,
		optFns ...func(*ivs.Options)) (*ivs.DeleteRecordingConfigurationOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     IVSRecordingConfigurationResource,
		Scope:    nuke.Account,
		Resource: &IVSRecordingConfiguration{},
		Lister:   &IVSRecordingConfigurationLister{},
		// A recording configuration cannot be deleted while a channel references it.
		DependsOn: []string{
			IVSChannelResource,
		},
	})
}

type IVSRecordingConfigurationLister struct {
	mockSvc IVSRecordingConfigurationClient
}

func (l *IVSRecordingConfigurationLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc IVSRecordingConfigurationClient
	if l.mockSvc != nil {
		svc = l.mockSvc
	} else {
		svc = ivs.NewFromConfig(*opts.Config)
	}

	var resources []resource.Resource

	paginator := ivs.NewListRecordingConfigurationsPaginator(svc, &ivs.ListRecordingConfigurationsInput{
		MaxResults: aws.Int32(50),
	})

	for paginator.HasMorePages() {
		resp, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for _, item := range resp.RecordingConfigurations {
			resources = append(resources, &IVSRecordingConfiguration{
				svc:   svc,
				ARN:   item.Arn,
				Name:  item.Name,
				State: string(item.State),
				Tags:  item.Tags,
			})
		}
	}

	return resources, nil
}

type IVSRecordingConfiguration struct {
	svc   IVSRecordingConfigurationClient
	ARN   *string
	Name  *string
	State string
	Tags  map[string]string
}

func (r *IVSRecordingConfiguration) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteRecordingConfiguration(ctx, &ivs.DeleteRecordingConfigurationInput{
		Arn: r.ARN,
	})
	return err
}

func (r *IVSRecordingConfiguration) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *IVSRecordingConfiguration) String() string {
	if r.Name != nil && *r.Name != "" {
		return *r.Name
	}
	return *r.ARN
}
