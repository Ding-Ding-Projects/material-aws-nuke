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

const IVSAdConfigurationResource = "IVSAdConfiguration"

// IVSAdConfigurationClient is the subset of the Amazon IVS API used by the ad configuration lister and resource.
type IVSAdConfigurationClient interface {
	ListAdConfigurations(ctx context.Context, params *ivs.ListAdConfigurationsInput,
		optFns ...func(*ivs.Options)) (*ivs.ListAdConfigurationsOutput, error)
	DeleteAdConfiguration(ctx context.Context, params *ivs.DeleteAdConfigurationInput,
		optFns ...func(*ivs.Options)) (*ivs.DeleteAdConfigurationOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     IVSAdConfigurationResource,
		Scope:    nuke.Account,
		Resource: &IVSAdConfiguration{},
		Lister:   &IVSAdConfigurationLister{},
		// Channels reference ad configurations, so remove channels first.
		DependsOn: []string{
			IVSChannelResource,
		},
	})
}

type IVSAdConfigurationLister struct {
	mockSvc IVSAdConfigurationClient
}

func (l *IVSAdConfigurationLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc IVSAdConfigurationClient
	if l.mockSvc != nil {
		svc = l.mockSvc
	} else {
		svc = ivs.NewFromConfig(*opts.Config)
	}

	var resources []resource.Resource

	paginator := ivs.NewListAdConfigurationsPaginator(svc, &ivs.ListAdConfigurationsInput{
		MaxResults: aws.Int32(50),
	})

	for paginator.HasMorePages() {
		resp, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for _, item := range resp.AdConfigurations {
			resources = append(resources, &IVSAdConfiguration{
				svc:  svc,
				ARN:  item.Arn,
				Name: item.Name,
				Tags: item.Tags,
			})
		}
	}

	return resources, nil
}

type IVSAdConfiguration struct {
	svc  IVSAdConfigurationClient
	ARN  *string
	Name *string
	Tags map[string]string
}

func (r *IVSAdConfiguration) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteAdConfiguration(ctx, &ivs.DeleteAdConfigurationInput{
		Arn: r.ARN,
	})
	return err
}

func (r *IVSAdConfiguration) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *IVSAdConfiguration) String() string {
	if r.Name != nil && *r.Name != "" {
		return *r.Name
	}
	return *r.ARN
}
