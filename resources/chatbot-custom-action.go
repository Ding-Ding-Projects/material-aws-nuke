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

const ChatbotCustomActionResource = "ChatbotCustomAction"

// ChatbotCustomActionClient is the interface for the chatbot operations used by the Chatbot custom action lister
// and resource. It exists so the List and Remove paths can be exercised with a mock.
type ChatbotCustomActionClient interface {
	ListCustomActions(ctx context.Context, params *chatbot.ListCustomActionsInput,
		optFns ...func(*chatbot.Options)) (*chatbot.ListCustomActionsOutput, error)
	ListTagsForResource(ctx context.Context, params *chatbot.ListTagsForResourceInput,
		optFns ...func(*chatbot.Options)) (*chatbot.ListTagsForResourceOutput, error)
	DeleteCustomAction(ctx context.Context, params *chatbot.DeleteCustomActionInput,
		optFns ...func(*chatbot.Options)) (*chatbot.DeleteCustomActionOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     ChatbotCustomActionResource,
		Scope:    nuke.Account,
		Resource: &ChatbotCustomAction{},
		Lister:   &ChatbotCustomActionLister{},
	})
}

type ChatbotCustomActionLister struct {
	mockSvc ChatbotCustomActionClient
}

func (l *ChatbotCustomActionLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc ChatbotCustomActionClient
	if l.mockSvc != nil {
		svc = l.mockSvc
	} else {
		svc = chatbot.NewFromConfig(*opts.Config)
	}

	var resources []resource.Resource

	params := &chatbot.ListCustomActionsInput{}
	paginator := chatbot.NewListCustomActionsPaginator(svc, params)

	for paginator.HasMorePages() {
		resp, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for _, item := range resp.CustomActions {
			tags := map[string]string{}
			tagsResp, err := svc.ListTagsForResource(ctx, &chatbot.ListTagsForResourceInput{
				ResourceARN: aws.String(item),
			})
			if err != nil {
				opts.Logger.WithError(err).Warnf("unable to fetch tags for Chatbot custom action: %s",
					aws.ToString(aws.String(item)))
			} else {
				for _, tag := range tagsResp.Tags {
					tags[aws.ToString(tag.TagKey)] = aws.ToString(tag.TagValue)
				}
			}

			resources = append(resources, &ChatbotCustomAction{
				svc:  svc,
				ARN:  aws.String(item),
				Tags: tags,
			})
		}
	}

	return resources, nil
}

// ChatbotCustomAction represents a Chatbot custom action.
type ChatbotCustomAction struct {
	svc  ChatbotCustomActionClient
	ARN  *string
	Tags map[string]string
}

// Chatbot resources are global, but the API is served from several Regions, so the same
// resource can be listed in more than one Region. Removal treats a resource that is already
// gone as removed.
func (r *ChatbotCustomAction) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteCustomAction(ctx, &chatbot.DeleteCustomActionInput{
		CustomActionArn: r.ARN,
	})
	var notFound *chatbottypes.ResourceNotFoundException
	if errors.As(err, &notFound) {
		return nil
	}
	return err
}

func (r *ChatbotCustomAction) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *ChatbotCustomAction) String() string {
	return aws.ToString(r.ARN)
}
