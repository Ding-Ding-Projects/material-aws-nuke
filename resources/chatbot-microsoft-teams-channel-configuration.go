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

const ChatbotMicrosoftTeamsChannelConfigurationResource = "ChatbotMicrosoftTeamsChannelConfiguration"

// ChatbotMicrosoftTeamsChannelConfigurationClient is the interface for the chatbot operations used by the
// Chatbot Microsoft Teams channel configuration lister and resource. It exists so the List and Remove paths can
// be exercised with a mock.
type ChatbotMicrosoftTeamsChannelConfigurationClient interface {
	ListMicrosoftTeamsChannelConfigurations(ctx context.Context, params *chatbot.ListMicrosoftTeamsChannelConfigurationsInput,
		optFns ...func(*chatbot.Options)) (*chatbot.ListMicrosoftTeamsChannelConfigurationsOutput, error)
	DeleteMicrosoftTeamsChannelConfiguration(ctx context.Context, params *chatbot.DeleteMicrosoftTeamsChannelConfigurationInput,
		optFns ...func(*chatbot.Options)) (*chatbot.DeleteMicrosoftTeamsChannelConfigurationOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     ChatbotMicrosoftTeamsChannelConfigurationResource,
		Scope:    nuke.Account,
		Resource: &ChatbotMicrosoftTeamsChannelConfiguration{},
		Lister:   &ChatbotMicrosoftTeamsChannelConfigurationLister{},
	})
}

type ChatbotMicrosoftTeamsChannelConfigurationLister struct {
	mockSvc ChatbotMicrosoftTeamsChannelConfigurationClient
}

func (l *ChatbotMicrosoftTeamsChannelConfigurationLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc ChatbotMicrosoftTeamsChannelConfigurationClient
	if l.mockSvc != nil {
		svc = l.mockSvc
	} else {
		svc = chatbot.NewFromConfig(*opts.Config)
	}

	var resources []resource.Resource

	params := &chatbot.ListMicrosoftTeamsChannelConfigurationsInput{}
	paginator := chatbot.NewListMicrosoftTeamsChannelConfigurationsPaginator(svc, params)

	for paginator.HasMorePages() {
		resp, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for i := range resp.TeamChannelConfigurations {
			item := &resp.TeamChannelConfigurations[i]
			resources = append(resources, &ChatbotMicrosoftTeamsChannelConfiguration{
				svc:         svc,
				ARN:         item.ChatConfigurationArn,
				Name:        item.ConfigurationName,
				TeamID:      item.TeamId,
				TeamName:    item.TeamName,
				ChannelName: item.ChannelName,
				State:       item.State,
				Tags:        chatbotTagsToMap(item.Tags),
			})
		}
	}

	return resources, nil
}

// ChatbotMicrosoftTeamsChannelConfiguration represents a Chatbot Microsoft Teams channel configuration.
type ChatbotMicrosoftTeamsChannelConfiguration struct {
	svc         ChatbotMicrosoftTeamsChannelConfigurationClient
	ARN         *string
	Name        *string
	TeamID      *string
	TeamName    *string
	ChannelName *string
	State       *string
	Tags        map[string]string
}

// Chatbot resources are global, but the API is served from several Regions, so the same
// resource can be listed in more than one Region. Removal treats a resource that is already
// gone as removed.
func (r *ChatbotMicrosoftTeamsChannelConfiguration) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteMicrosoftTeamsChannelConfiguration(ctx, &chatbot.DeleteMicrosoftTeamsChannelConfigurationInput{
		ChatConfigurationArn: r.ARN,
	})
	var notFound *chatbottypes.ResourceNotFoundException
	if errors.As(err, &notFound) {
		return nil
	}
	return err
}

func (r *ChatbotMicrosoftTeamsChannelConfiguration) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *ChatbotMicrosoftTeamsChannelConfiguration) String() string {
	return aws.ToString(r.Name)
}
