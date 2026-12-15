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

const KafkaConnectCustomPluginResource = "KafkaConnectCustomPlugin"

// KafkaConnectCustomPluginClient is the interface for the kafkaconnect operations used by the MSK Connect custom
// plugin lister and resource. It exists so the List and Remove paths can be exercised with a mock.
type KafkaConnectCustomPluginClient interface {
	ListCustomPlugins(ctx context.Context, params *kafkaconnect.ListCustomPluginsInput,
		optFns ...func(*kafkaconnect.Options)) (*kafkaconnect.ListCustomPluginsOutput, error)
	ListTagsForResource(ctx context.Context, params *kafkaconnect.ListTagsForResourceInput,
		optFns ...func(*kafkaconnect.Options)) (*kafkaconnect.ListTagsForResourceOutput, error)
	DeleteCustomPlugin(ctx context.Context, params *kafkaconnect.DeleteCustomPluginInput,
		optFns ...func(*kafkaconnect.Options)) (*kafkaconnect.DeleteCustomPluginOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     KafkaConnectCustomPluginResource,
		Scope:    nuke.Account,
		Resource: &KafkaConnectCustomPlugin{},
		Lister:   &KafkaConnectCustomPluginLister{},
		DependsOn: []string{
			KafkaConnectConnectorResource,
		},
	})
}

type KafkaConnectCustomPluginLister struct {
	mockSvc KafkaConnectCustomPluginClient
}

func (l *KafkaConnectCustomPluginLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc KafkaConnectCustomPluginClient
	if l.mockSvc != nil {
		svc = l.mockSvc
	} else {
		svc = kafkaconnect.NewFromConfig(*opts.Config)
	}

	var resources []resource.Resource

	params := &kafkaconnect.ListCustomPluginsInput{}
	paginator := kafkaconnect.NewListCustomPluginsPaginator(svc, params)

	for paginator.HasMorePages() {
		resp, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for i := range resp.CustomPlugins {
			item := &resp.CustomPlugins[i]
			tags := map[string]string{}
			tagsResp, err := svc.ListTagsForResource(ctx, &kafkaconnect.ListTagsForResourceInput{
				ResourceArn: item.CustomPluginArn,
			})
			if err != nil {
				opts.Logger.WithError(err).Warnf("unable to fetch tags for MSK Connect custom plugin: %s",
					aws.ToString(item.CustomPluginArn))
			} else {
				for k, v := range tagsResp.Tags {
					tags[k] = v
				}
			}

			resources = append(resources, &KafkaConnectCustomPlugin{
				svc:       svc,
				ARN:       item.CustomPluginArn,
				Name:      item.Name,
				State:     string(item.CustomPluginState),
				CreatedAt: item.CreationTime,
				Tags:      tags,
			})
		}
	}

	return resources, nil
}

// KafkaConnectCustomPlugin represents an MSK Connect custom plugin.
type KafkaConnectCustomPlugin struct {
	svc       KafkaConnectCustomPluginClient
	ARN       *string
	Name      *string
	State     string
	CreatedAt *time.Time
	Tags      map[string]string
}

func (r *KafkaConnectCustomPlugin) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteCustomPlugin(ctx, &kafkaconnect.DeleteCustomPluginInput{
		CustomPluginArn: r.ARN,
	})
	return err
}

func (r *KafkaConnectCustomPlugin) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *KafkaConnectCustomPlugin) String() string {
	return aws.ToString(r.Name)
}
