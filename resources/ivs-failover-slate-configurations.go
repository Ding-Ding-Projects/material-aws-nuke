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

const IVSFailoverSlateConfigurationResource = "IVSFailoverSlateConfiguration"

// IVSFailoverSlateConfigurationClient is the subset of the Amazon IVS API used by the failover slate configuration lister and resource.
type IVSFailoverSlateConfigurationClient interface {
	ListFailoverSlateConfigurations(ctx context.Context, params *ivs.ListFailoverSlateConfigurationsInput,
		optFns ...func(*ivs.Options)) (*ivs.ListFailoverSlateConfigurationsOutput, error)
	DeleteFailoverSlateConfiguration(ctx context.Context, params *ivs.DeleteFailoverSlateConfigurationInput,
		optFns ...func(*ivs.Options)) (*ivs.DeleteFailoverSlateConfigurationOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     IVSFailoverSlateConfigurationResource,
		Scope:    nuke.Account,
		Resource: &IVSFailoverSlateConfiguration{},
		Lister:   &IVSFailoverSlateConfigurationLister{},
		// Channels reference failover slate configurations, so remove channels first.
		DependsOn: []string{
			IVSChannelResource,
		},
	})
}

type IVSFailoverSlateConfigurationLister struct {
	mockSvc IVSFailoverSlateConfigurationClient
}

func (l *IVSFailoverSlateConfigurationLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc IVSFailoverSlateConfigurationClient
	if l.mockSvc != nil {
		svc = l.mockSvc
	} else {
		svc = ivs.NewFromConfig(*opts.Config)
	}

	var resources []resource.Resource

	paginator := ivs.NewListFailoverSlateConfigurationsPaginator(svc, &ivs.ListFailoverSlateConfigurationsInput{
		MaxResults: aws.Int32(50),
	})

	for paginator.HasMorePages() {
		resp, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for _, item := range resp.FailoverSlateConfigurations {
			resources = append(resources, &IVSFailoverSlateConfiguration{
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

type IVSFailoverSlateConfiguration struct {
	svc   IVSFailoverSlateConfigurationClient
	ARN   *string
	Name  *string
	State string
	Tags  map[string]string
}

func (r *IVSFailoverSlateConfiguration) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteFailoverSlateConfiguration(ctx, &ivs.DeleteFailoverSlateConfigurationInput{
		Arn: r.ARN,
	})
	return err
}

func (r *IVSFailoverSlateConfiguration) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *IVSFailoverSlateConfiguration) String() string {
	if r.Name != nil && *r.Name != "" {
		return *r.Name
	}
	return *r.ARN
}
