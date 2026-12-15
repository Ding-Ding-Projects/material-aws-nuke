package resources

import (
	"context"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/kafkaconnect"

	"github.com/ekristen/libnuke/pkg/registry"
	"github.com/ekristen/libnuke/pkg/resource"
	"github.com/ekristen/libnuke/pkg/types"

	"github.com/ekristen/aws-nuke/v3/pkg/nuke"
)

const KafkaConnectWorkerConfigurationResource = "KafkaConnectWorkerConfiguration"

// KafkaConnectWorkerConfigurationClient is the interface for the kafkaconnect operations used by the MSK Connect
// worker configuration lister and resource. It exists so the List and Remove paths can be exercised with a mock.
type KafkaConnectWorkerConfigurationClient interface {
	ListWorkerConfigurations(ctx context.Context, params *kafkaconnect.ListWorkerConfigurationsInput,
		optFns ...func(*kafkaconnect.Options)) (*kafkaconnect.ListWorkerConfigurationsOutput, error)
	ListTagsForResource(ctx context.Context, params *kafkaconnect.ListTagsForResourceInput,
		optFns ...func(*kafkaconnect.Options)) (*kafkaconnect.ListTagsForResourceOutput, error)
	DeleteWorkerConfiguration(ctx context.Context, params *kafkaconnect.DeleteWorkerConfigurationInput,
		optFns ...func(*kafkaconnect.Options)) (*kafkaconnect.DeleteWorkerConfigurationOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     KafkaConnectWorkerConfigurationResource,
		Scope:    nuke.Account,
		Resource: &KafkaConnectWorkerConfiguration{},
		Lister:   &KafkaConnectWorkerConfigurationLister{},
		DependsOn: []string{
			KafkaConnectConnectorResource,
		},
	})
}

type KafkaConnectWorkerConfigurationLister struct {
	mockSvc KafkaConnectWorkerConfigurationClient
}

func (l *KafkaConnectWorkerConfigurationLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc KafkaConnectWorkerConfigurationClient
	if l.mockSvc != nil {
		svc = l.mockSvc
	} else {
		svc = kafkaconnect.NewFromConfig(*opts.Config)
	}

	var resources []resource.Resource

	params := &kafkaconnect.ListWorkerConfigurationsInput{}
	paginator := kafkaconnect.NewListWorkerConfigurationsPaginator(svc, params)

	for paginator.HasMorePages() {
		resp, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for i := range resp.WorkerConfigurations {
			item := &resp.WorkerConfigurations[i]
			tags := map[string]string{}
			tagsResp, err := svc.ListTagsForResource(ctx, &kafkaconnect.ListTagsForResourceInput{
				ResourceArn: item.WorkerConfigurationArn,
			})
			if err != nil {
				opts.Logger.WithError(err).Warnf("unable to fetch tags for MSK Connect worker configuration: %s",
					aws.ToString(item.WorkerConfigurationArn))
			} else {
				for k, v := range tagsResp.Tags {
					tags[k] = v
				}
			}

			resources = append(resources, &KafkaConnectWorkerConfiguration{
				svc:       svc,
				ARN:       item.WorkerConfigurationArn,
				Name:      item.Name,
				State:     string(item.WorkerConfigurationState),
				CreatedAt: item.CreationTime,
				Tags:      tags,
			})
		}
	}

	return resources, nil
}

// KafkaConnectWorkerConfiguration represents an MSK Connect worker configuration.
type KafkaConnectWorkerConfiguration struct {
	svc       KafkaConnectWorkerConfigurationClient
	ARN       *string
	Name      *string
	State     string
	CreatedAt *time.Time
	Tags      map[string]string
}

func (r *KafkaConnectWorkerConfiguration) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteWorkerConfiguration(ctx, &kafkaconnect.DeleteWorkerConfigurationInput{
		WorkerConfigurationArn: r.ARN,
	})
	return err
}

func (r *KafkaConnectWorkerConfiguration) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *KafkaConnectWorkerConfiguration) String() string {
	return aws.ToString(r.Name)
}
