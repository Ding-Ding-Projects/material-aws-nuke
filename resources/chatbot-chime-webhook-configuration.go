package resources

import (
	"context"
	"errors"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/chatbot"
	chatbottypes "github.com/aws/aws-sdk-go-v2/service/chatbot/types"

	"github.com/ekristen/libnuke/pkg/registry"
	"github.com/ekristen/libnuke/pkg/resource"
	"github.com/ekristen/libnuke/pkg/types"

	"github.com/ekristen/aws-nuke/v3/pkg/nuke"
)

const ChatbotChimeWebhookConfigurationResource = "ChatbotChimeWebhookConfiguration"

// ChatbotChimeWebhookConfigurationClient is the interface for the chatbot operations used by the Chatbot Amazon
// Chime webhook configuration lister and resource. It exists so the List and Remove paths can be exercised with
// a mock.
type ChatbotChimeWebhookConfigurationClient interface {
	DescribeChimeWebhookConfigurations(ctx context.Context, params *chatbot.DescribeChimeWebhookConfigurationsInput,
		optFns ...func(*chatbot.Options)) (*chatbot.DescribeChimeWebhookConfigurationsOutput, error)
	DeleteChimeWebhookConfiguration(ctx context.Context, params *chatbot.DeleteChimeWebhookConfigurationInput,
		optFns ...func(*chatbot.Options)) (*chatbot.DeleteChimeWebhookConfigurationOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     ChatbotChimeWebhookConfigurationResource,
		Scope:    nuke.Account,
		Resource: &ChatbotChimeWebhookConfiguration{},
		Lister:   &ChatbotChimeWebhookConfigurationLister{},
	})
}

type ChatbotChimeWebhookConfigurationLister struct {
	mockSvc ChatbotChimeWebhookConfigurationClient
}

func (l *ChatbotChimeWebhookConfigurationLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc ChatbotChimeWebhookConfigurationClient
	if l.mockSvc != nil {
		svc = l.mockSvc
	} else {
		svc = chatbot.NewFromConfig(*opts.Config)
	}

	var resources []resource.Resource

	params := &chatbot.DescribeChimeWebhookConfigurationsInput{}
	paginator := chatbot.NewDescribeChimeWebhookConfigurationsPaginator(svc, params)

	for paginator.HasMorePages() {
		resp, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for i := range resp.WebhookConfigurations {
			item := &resp.WebhookConfigurations[i]
			resources = append(resources, &ChatbotChimeWebhookConfiguration{
				svc:         svc,
				ARN:         item.ChatConfigurationArn,
				Name:        item.ConfigurationName,
				Description: item.WebhookDescription,
				State:       item.State,
				Tags:        chatbotTagsToMap(item.Tags),
			})
		}
	}

	return resources, nil
}

// ChatbotChimeWebhookConfiguration represents a Chatbot Amazon Chime webhook configuration.
type ChatbotChimeWebhookConfiguration struct {
	svc         ChatbotChimeWebhookConfigurationClient
	ARN         *string
	Name        *string
	Description *string
	State       *string
	Tags        map[string]string
}

// Chatbot resources are global, but the API is served from several Regions, so the same
// resource can be listed in more than one Region. Removal treats a resource that is already
// gone as removed.
func (r *ChatbotChimeWebhookConfiguration) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteChimeWebhookConfiguration(ctx, &chatbot.DeleteChimeWebhookConfigurationInput{
		ChatConfigurationArn: r.ARN,
	})
	var notFound *chatbottypes.ResourceNotFoundException
	if errors.As(err, &notFound) {
		return nil
	}
	return err
}

func (r *ChatbotChimeWebhookConfiguration) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *ChatbotChimeWebhookConfiguration) String() string {
	return aws.ToString(r.Name)
}
