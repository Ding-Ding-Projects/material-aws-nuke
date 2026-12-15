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

const ChatbotSlackWorkspaceAuthorizationResource = "ChatbotSlackWorkspaceAuthorization"

// ChatbotSlackWorkspaceAuthorizationClient is the interface for the chatbot operations used by the Chatbot Slack
// workspace authorization lister and resource. It exists so the List and Remove paths can be exercised with a
// mock.
type ChatbotSlackWorkspaceAuthorizationClient interface {
	DescribeSlackWorkspaces(ctx context.Context, params *chatbot.DescribeSlackWorkspacesInput,
		optFns ...func(*chatbot.Options)) (*chatbot.DescribeSlackWorkspacesOutput, error)
	DeleteSlackWorkspaceAuthorization(ctx context.Context, params *chatbot.DeleteSlackWorkspaceAuthorizationInput,
		optFns ...func(*chatbot.Options)) (*chatbot.DeleteSlackWorkspaceAuthorizationOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     ChatbotSlackWorkspaceAuthorizationResource,
		Scope:    nuke.Account,
		Resource: &ChatbotSlackWorkspaceAuthorization{},
		Lister:   &ChatbotSlackWorkspaceAuthorizationLister{},
		DependsOn: []string{
			ChatbotSlackChannelConfigurationResource,
		},
	})
}

type ChatbotSlackWorkspaceAuthorizationLister struct {
	mockSvc ChatbotSlackWorkspaceAuthorizationClient
}

func (l *ChatbotSlackWorkspaceAuthorizationLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc ChatbotSlackWorkspaceAuthorizationClient
	if l.mockSvc != nil {
		svc = l.mockSvc
	} else {
		svc = chatbot.NewFromConfig(*opts.Config)
	}

	var resources []resource.Resource

	params := &chatbot.DescribeSlackWorkspacesInput{}
	paginator := chatbot.NewDescribeSlackWorkspacesPaginator(svc, params)

	for paginator.HasMorePages() {
		resp, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for i := range resp.SlackWorkspaces {
			item := &resp.SlackWorkspaces[i]
			resources = append(resources, &ChatbotSlackWorkspaceAuthorization{
				svc:      svc,
				TeamID:   item.SlackTeamId,
				TeamName: item.SlackTeamName,
				State:    item.State,
			})
		}
	}

	return resources, nil
}

// ChatbotSlackWorkspaceAuthorization represents a Chatbot Slack workspace authorization.
type ChatbotSlackWorkspaceAuthorization struct {
	svc      ChatbotSlackWorkspaceAuthorizationClient
	TeamID   *string
	TeamName *string
	State    *string
}

// Chatbot resources are global, but the API is served from several Regions, so the same
// resource can be listed in more than one Region. Removal treats a resource that is already
// gone as removed.
func (r *ChatbotSlackWorkspaceAuthorization) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteSlackWorkspaceAuthorization(ctx, &chatbot.DeleteSlackWorkspaceAuthorizationInput{
		SlackTeamId: r.TeamID,
	})
	var notFound *chatbottypes.ResourceNotFoundException
	if errors.As(err, &notFound) {
		return nil
	}
	return err
}

func (r *ChatbotSlackWorkspaceAuthorization) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *ChatbotSlackWorkspaceAuthorization) String() string {
	return aws.ToString(r.TeamName)
}
