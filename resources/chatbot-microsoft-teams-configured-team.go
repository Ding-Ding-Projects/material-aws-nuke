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

const ChatbotMicrosoftTeamsConfiguredTeamResource = "ChatbotMicrosoftTeamsConfiguredTeam"

// ChatbotMicrosoftTeamsConfiguredTeamClient is the interface for the chatbot operations used by the Chatbot
// Microsoft Teams configured team lister and resource. It exists so the List and Remove paths can be exercised
// with a mock.
type ChatbotMicrosoftTeamsConfiguredTeamClient interface {
	ListMicrosoftTeamsConfiguredTeams(ctx context.Context, params *chatbot.ListMicrosoftTeamsConfiguredTeamsInput,
		optFns ...func(*chatbot.Options)) (*chatbot.ListMicrosoftTeamsConfiguredTeamsOutput, error)
	DeleteMicrosoftTeamsConfiguredTeam(ctx context.Context, params *chatbot.DeleteMicrosoftTeamsConfiguredTeamInput,
		optFns ...func(*chatbot.Options)) (*chatbot.DeleteMicrosoftTeamsConfiguredTeamOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     ChatbotMicrosoftTeamsConfiguredTeamResource,
		Scope:    nuke.Account,
		Resource: &ChatbotMicrosoftTeamsConfiguredTeam{},
		Lister:   &ChatbotMicrosoftTeamsConfiguredTeamLister{},
		DependsOn: []string{
			ChatbotMicrosoftTeamsChannelConfigurationResource,
		},
	})
}

type ChatbotMicrosoftTeamsConfiguredTeamLister struct {
	mockSvc ChatbotMicrosoftTeamsConfiguredTeamClient
}

func (l *ChatbotMicrosoftTeamsConfiguredTeamLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc ChatbotMicrosoftTeamsConfiguredTeamClient
	if l.mockSvc != nil {
		svc = l.mockSvc
	} else {
		svc = chatbot.NewFromConfig(*opts.Config)
	}

	var resources []resource.Resource

	params := &chatbot.ListMicrosoftTeamsConfiguredTeamsInput{}
	paginator := chatbot.NewListMicrosoftTeamsConfiguredTeamsPaginator(svc, params)

	for paginator.HasMorePages() {
		resp, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for i := range resp.ConfiguredTeams {
			item := &resp.ConfiguredTeams[i]
			resources = append(resources, &ChatbotMicrosoftTeamsConfiguredTeam{
				svc:      svc,
				TeamID:   item.TeamId,
				TeamName: item.TeamName,
				TenantID: item.TenantId,
				State:    item.State,
			})
		}
	}

	return resources, nil
}

// ChatbotMicrosoftTeamsConfiguredTeam represents a Chatbot Microsoft Teams configured team.
type ChatbotMicrosoftTeamsConfiguredTeam struct {
	svc      ChatbotMicrosoftTeamsConfiguredTeamClient
	TeamID   *string
	TeamName *string
	TenantID *string
	State    *string
}

// Chatbot resources are global, but the API is served from several Regions, so the same
// resource can be listed in more than one Region. Removal treats a resource that is already
// gone as removed.
func (r *ChatbotMicrosoftTeamsConfiguredTeam) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteMicrosoftTeamsConfiguredTeam(ctx, &chatbot.DeleteMicrosoftTeamsConfiguredTeamInput{
		TeamId: r.TeamID,
	})
	var notFound *chatbottypes.ResourceNotFoundException
	if errors.As(err, &notFound) {
		return nil
	}
	return err
}

func (r *ChatbotMicrosoftTeamsConfiguredTeam) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *ChatbotMicrosoftTeamsConfiguredTeam) String() string {
	return aws.ToString(r.TeamName)
}
