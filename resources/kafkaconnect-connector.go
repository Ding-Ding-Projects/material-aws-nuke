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

const KafkaConnectConnectorResource = "KafkaConnectConnector"

// KafkaConnectConnectorClient is the interface for the kafkaconnect operations used by the MSK Connect connector
// lister and resource. It exists so the List and Remove paths can be exercised with a mock.
type KafkaConnectConnectorClient interface {
	ListConnectors(ctx context.Context, params *kafkaconnect.ListConnectorsInput,
		optFns ...func(*kafkaconnect.Options)) (*kafkaconnect.ListConnectorsOutput, error)
	ListTagsForResource(ctx context.Context, params *kafkaconnect.ListTagsForResourceInput,
		optFns ...func(*kafkaconnect.Options)) (*kafkaconnect.ListTagsForResourceOutput, error)
	DeleteConnector(ctx context.Context, params *kafkaconnect.DeleteConnectorInput,
		optFns ...func(*kafkaconnect.Options)) (*kafkaconnect.DeleteConnectorOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     KafkaConnectConnectorResource,
		Scope:    nuke.Account,
		Resource: &KafkaConnectConnector{},
		Lister:   &KafkaConnectConnectorLister{},
	})
}

type KafkaConnectConnectorLister struct {
	mockSvc KafkaConnectConnectorClient
}

func (l *KafkaConnectConnectorLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc KafkaConnectConnectorClient
	if l.mockSvc != nil {
		svc = l.mockSvc
	} else {
		svc = kafkaconnect.NewFromConfig(*opts.Config)
	}

	var resources []resource.Resource

	params := &kafkaconnect.ListConnectorsInput{}
	paginator := kafkaconnect.NewListConnectorsPaginator(svc, params)

	for paginator.HasMorePages() {
		resp, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for i := range resp.Connectors {
			item := &resp.Connectors[i]
			tags := map[string]string{}
			tagsResp, err := svc.ListTagsForResource(ctx, &kafkaconnect.ListTagsForResourceInput{
				ResourceArn: item.ConnectorArn,
			})
			if err != nil {
				opts.Logger.WithError(err).Warnf("unable to fetch tags for MSK Connect connector: %s",
					aws.ToString(item.ConnectorArn))
			} else {
				for k, v := range tagsResp.Tags {
					tags[k] = v
				}
			}

			resources = append(resources, &KafkaConnectConnector{
				svc:            svc,
				ARN:            item.ConnectorArn,
				Name:           item.ConnectorName,
				State:          string(item.ConnectorState),
				CurrentVersion: item.CurrentVersion,
				CreatedAt:      item.CreationTime,
				Tags:           tags,
			})
		}
	}

	return resources, nil
}

// KafkaConnectConnector represents an MSK Connect connector.
type KafkaConnectConnector struct {
	svc            KafkaConnectConnectorClient
	ARN            *string
	Name           *string
	State          string
	CurrentVersion *string
	CreatedAt      *time.Time
	Tags           map[string]string
}

func (r *KafkaConnectConnector) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteConnector(ctx, &kafkaconnect.DeleteConnectorInput{
		ConnectorArn:   r.ARN,
		CurrentVersion: r.CurrentVersion,
	})
	return err
}

func (r *KafkaConnectConnector) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *KafkaConnectConnector) String() string {
	return aws.ToString(r.Name)
}
