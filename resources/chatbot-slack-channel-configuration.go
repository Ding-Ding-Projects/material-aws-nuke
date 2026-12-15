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

const ChatbotSlackChannelConfigurationResource = "ChatbotSlackChannelConfiguration"

// ChatbotSlackChannelConfigurationClient is the interface for the chatbot operations used by the Chatbot Slack
// channel configuration lister and resource. It exists so the List and Remove paths can be exercised with a
// mock.
type ChatbotSlackChannelConfigurationClient interface {
	DescribeSlackChannelConfigurations(ctx context.Context, params *chatbot.DescribeSlackChannelConfigurationsInput,
		optFns ...func(*chatbot.Options)) (*chatbot.DescribeSlackChannelConfigurationsOutput, error)
	DeleteSlackChannelConfiguration(ctx context.Context, params *chatbot.DeleteSlackChannelConfigurationInput,
		optFns ...func(*chatbot.Options)) (*chatbot.DeleteSlackChannelConfigurationOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     ChatbotSlackChannelConfigurationResource,
		Scope:    nuke.Account,
		Resource: &ChatbotSlackChannelConfiguration{},
		Lister:   &ChatbotSlackChannelConfigurationLister{},
	})
}

type ChatbotSlackChannelConfigurationLister struct {
	mockSvc ChatbotSlackChannelConfigurationClient
}

func (l *ChatbotSlackChannelConfigurationLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc ChatbotSlackChannelConfigurationClient
	if l.mockSvc != nil {
		svc = l.mockSvc
	} else {
		svc = chatbot.NewFromConfig(*opts.Config)
	}

	var resources []resource.Resource

	params := &chatbot.DescribeSlackChannelConfigurationsInput{}
	paginator := chatbot.NewDescribeSlackChannelConfigurationsPaginator(svc, params)

	for paginator.HasMorePages() {
		resp, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for i := range resp.SlackChannelConfigurations {
			item := &resp.SlackChannelConfigurations[i]
			resources = append(resources, &ChatbotSlackChannelConfiguration{
				svc:              svc,
				ARN:              item.ChatConfigurationArn,
				Name:             item.ConfigurationName,
				SlackTeamID:      item.SlackTeamId,
				SlackTeamName:    item.SlackTeamName,
				SlackChannelName: item.SlackChannelName,
				State:            item.State,
				Tags:             chatbotTagsToMap(item.Tags),
			})
		}
	}

	return resources, nil
}

// ChatbotSlackChannelConfiguration represents a Chatbot Slack channel configuration.
type ChatbotSlackChannelConfiguration struct {
	svc              ChatbotSlackChannelConfigurationClient
	ARN              *string
	Name             *string
	SlackTeamID      *string
	SlackTeamName    *string
	SlackChannelName *string
	State            *string
	Tags             map[string]string
}

// Chatbot resources are global, but the API is served from several Regions, so the same
// resource can be listed in more than one Region. Removal treats a resource that is already
// gone as removed.
func (r *ChatbotSlackChannelConfiguration) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteSlackChannelConfiguration(ctx, &chatbot.DeleteSlackChannelConfigurationInput{
		ChatConfigurationArn: r.ARN,
	})
	var notFound *chatbottypes.ResourceNotFoundException
	if errors.As(err, &notFound) {
		return nil
	}
	return err
}

func (r *ChatbotSlackChannelConfiguration) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *ChatbotSlackChannelConfiguration) String() string {
	return aws.ToString(r.Name)
}

// chatbotTagsToMap converts the tag list returned by Chatbot into a map.
func chatbotTagsToMap(tags []chatbottypes.Tag) map[string]string {
	out := make(map[string]string, len(tags))
	for _, tag := range tags {
		out[aws.ToString(tag.TagKey)] = aws.ToString(tag.TagValue)
	}
	return out
}
