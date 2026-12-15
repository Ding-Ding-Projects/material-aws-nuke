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

const IVSRealTimeStorageConfigurationResource = "IVSRealTimeStorageConfiguration"

// IVSRealTimeStorageConfigurationClient is the subset of the Amazon IVS Real-Time Streaming API used by the storage configuration
// lister and resource.
type IVSRealTimeStorageConfigurationClient interface {
	ListStorageConfigurations(ctx context.Context, params *ivsrealtime.ListStorageConfigurationsInput,
		optFns ...func(*ivsrealtime.Options)) (*ivsrealtime.ListStorageConfigurationsOutput, error)
	DeleteStorageConfiguration(ctx context.Context, params *ivsrealtime.DeleteStorageConfigurationInput,
		optFns ...func(*ivsrealtime.Options)) (*ivsrealtime.DeleteStorageConfigurationOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     IVSRealTimeStorageConfigurationResource,
		Scope:    nuke.Account,
		Resource: &IVSRealTimeStorageConfiguration{},
		Lister:   &IVSRealTimeStorageConfigurationLister{},
		// A storage configuration cannot be deleted while a composition uses it.
		DependsOn: []string{
			IVSRealTimeCompositionResource,
		},
	})
}

type IVSRealTimeStorageConfigurationLister struct {
	mockSvc IVSRealTimeStorageConfigurationClient
}

func (l *IVSRealTimeStorageConfigurationLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc IVSRealTimeStorageConfigurationClient
	if l.mockSvc != nil {
		svc = l.mockSvc
	} else {
		svc = ivsrealtime.NewFromConfig(*opts.Config)
	}

	var resources []resource.Resource

	paginator := ivsrealtime.NewListStorageConfigurationsPaginator(svc, &ivsrealtime.ListStorageConfigurationsInput{
		MaxResults: aws.Int32(100),
	})

	for paginator.HasMorePages() {
		resp, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for _, item := range resp.StorageConfigurations {
			r := &IVSRealTimeStorageConfiguration{
				svc:  svc,
				ARN:  item.Arn,
				Name: item.Name,
				Tags: item.Tags,
			}
			if item.S3 != nil {
				r.BucketName = item.S3.BucketName
			}
			resources = append(resources, r)
		}
	}

	return resources, nil
}

type IVSRealTimeStorageConfiguration struct {
	svc        IVSRealTimeStorageConfigurationClient
	ARN        *string
	Name       *string
	BucketName *string
	Tags       map[string]string
}

func (r *IVSRealTimeStorageConfiguration) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteStorageConfiguration(ctx, &ivsrealtime.DeleteStorageConfigurationInput{
		Arn: r.ARN,
	})
	return err
}

func (r *IVSRealTimeStorageConfiguration) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *IVSRealTimeStorageConfiguration) String() string {
	if r.Name != nil && *r.Name != "" {
		return *r.Name
	}
	return *r.ARN
}
