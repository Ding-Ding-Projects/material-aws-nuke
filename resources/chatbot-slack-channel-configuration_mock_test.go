package resources

import (
	"context"
	"testing"

	"github.com/gotidy/ptr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/chatbot"
	chatbottypes "github.com/aws/aws-sdk-go-v2/service/chatbot/types"
)

type mockChatbotSlackChannelConfigurationClient struct {
	mock.Mock
}

func (m *mockChatbotSlackChannelConfigurationClient) DescribeSlackChannelConfigurations(ctx context.Context,
	params *chatbot.DescribeSlackChannelConfigurationsInput, _ ...func(*chatbot.Options),
) (*chatbot.DescribeSlackChannelConfigurationsOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*chatbot.DescribeSlackChannelConfigurationsOutput), args.Error(1)
}

func (m *mockChatbotSlackChannelConfigurationClient) DeleteSlackChannelConfiguration(ctx context.Context,
	params *chatbot.DeleteSlackChannelConfigurationInput, _ ...func(*chatbot.Options),
) (*chatbot.DeleteSlackChannelConfigurationOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*chatbot.DeleteSlackChannelConfigurationOutput), args.Error(1)
}

func Test_ChatbotSlackChannelConfiguration_Properties(t *testing.T) {
	a := assert.New(t)

	r := &ChatbotSlackChannelConfiguration{
		ARN:              ptr.String("cscc-arn"),
		Name:             ptr.String("cscc-name"),
		SlackTeamID:      ptr.String("cscc-slack-team-id"),
		SlackTeamName:    ptr.String("cscc-slack-team-name"),
		SlackChannelName: ptr.String("cscc-slack-channel-name"),
		State:            ptr.String("cscc-state"),
		Tags:             map[string]string{"cscc-tag": "cscc-tag-value"},
	}

	props := r.Properties()

	a.Equal("cscc-arn", props.Get("ARN"))
	a.Equal("cscc-name", props.Get("Name"))
	a.Equal("cscc-slack-team-id", props.Get("SlackTeamID"))
	a.Equal("cscc-slack-team-name", props.Get("SlackTeamName"))
	a.Equal("cscc-slack-channel-name", props.Get("SlackChannelName"))
	a.Equal("cscc-state", props.Get("State"))
	a.Equal("cscc-tag-value", props.Get("tag:cscc-tag"))
}

func Test_ChatbotSlackChannelConfiguration_String(t *testing.T) {
	a := assert.New(t)

	r := &ChatbotSlackChannelConfiguration{
		Name: ptr.String("cscc-name-string"),
	}

	a.Equal("cscc-name-string", r.String())
}

func Test_Mock_ChatbotSlackChannelConfiguration_Remove(t *testing.T) {
	a := assert.New(t)

	mockSvc := new(mockChatbotSlackChannelConfigurationClient)

	r := &ChatbotSlackChannelConfiguration{
		svc: mockSvc,
		ARN: ptr.String("cscc-arn-remove"),
	}

	mockSvc.On("DeleteSlackChannelConfiguration", mock.Anything, &chatbot.DeleteSlackChannelConfigurationInput{
		ChatConfigurationArn: ptr.String("cscc-arn-remove"),
	}).Return(&chatbot.DeleteSlackChannelConfigurationOutput{}, nil).Once()

	err := r.Remove(context.TODO())
	a.NoError(err)
	mockSvc.AssertExpectations(t)
}

func Test_Mock_ChatbotSlackChannelConfiguration_Remove_AlreadyGone(t *testing.T) {
	a := assert.New(t)

	mockSvc := new(mockChatbotSlackChannelConfigurationClient)

	r := &ChatbotSlackChannelConfiguration{
		svc: mockSvc,
		ARN: ptr.String("cscc-arn-gone"),
	}

	notFound := &chatbottypes.ResourceNotFoundException{Message: ptr.String("not found")}
	mockSvc.On("DeleteSlackChannelConfiguration", mock.Anything, mock.Anything).Return(
		(*chatbot.DeleteSlackChannelConfigurationOutput)(nil), notFound).Once()

	err := r.Remove(context.TODO())
	a.NoError(err)
	mockSvc.AssertExpectations(t)
}

func Test_Mock_ChatbotSlackChannelConfiguration_List(t *testing.T) {
	a := assert.New(t)
	tagKey := "cscc-tag"
	tagValue := "cscc-tag-value"

	mockSvc := new(mockChatbotSlackChannelConfigurationClient)

	firstPage := mock.MatchedBy(func(in *chatbot.DescribeSlackChannelConfigurationsInput) bool {
		return in.NextToken == nil
	})
	secondPage := mock.MatchedBy(func(in *chatbot.DescribeSlackChannelConfigurationsInput) bool {
		return aws.ToString(in.NextToken) == "cscc-page-2"
	})

	page1 := &chatbot.DescribeSlackChannelConfigurationsOutput{
		SlackChannelConfigurations: []chatbottypes.SlackChannelConfiguration{
			{
				ChatConfigurationArn: ptr.String("cscc-arn-0"),
				ConfigurationName:    ptr.String("cscc-name-0"),
				SlackTeamId:          ptr.String("cscc-slack-team-id-0"),
				SlackTeamName:        ptr.String("cscc-slack-team-name-0"),
				SlackChannelName:     ptr.String("cscc-slack-channel-name-0"),
				State:                ptr.String("cscc-state-0"),
				Tags:                 []chatbottypes.Tag{{TagKey: ptr.String(tagKey), TagValue: ptr.String(tagValue)}},
			},
		},
		NextToken: ptr.String("cscc-page-2"),
	}
	mockSvc.On("DescribeSlackChannelConfigurations", mock.Anything, firstPage).Return(page1, nil).Once()

	page2 := &chatbot.DescribeSlackChannelConfigurationsOutput{
		SlackChannelConfigurations: []chatbottypes.SlackChannelConfiguration{
			{
				ChatConfigurationArn: ptr.String("cscc-arn-1"),
				ConfigurationName:    ptr.String("cscc-name-1"),
				SlackTeamId:          ptr.String("cscc-slack-team-id-1"),
				SlackTeamName:        ptr.String("cscc-slack-team-name-1"),
				SlackChannelName:     ptr.String("cscc-slack-channel-name-1"),
				State:                ptr.String("cscc-state-1"),
				Tags:                 []chatbottypes.Tag{{TagKey: ptr.String(tagKey), TagValue: ptr.String(tagValue)}},
			},
		},
	}
	mockSvc.On("DescribeSlackChannelConfigurations", mock.Anything, secondPage).Return(page2, nil).Once()

	lister := ChatbotSlackChannelConfigurationLister{mockSvc: mockSvc}

	resources, err := lister.List(context.TODO(), testListerOpts)
	a.NoError(err)
	a.Len(resources, 2)

	r := resources[0].(*ChatbotSlackChannelConfiguration)
	a.Equal("cscc-arn-0", aws.ToString(r.ARN))
	a.Equal("cscc-name-0", aws.ToString(r.Name))
	a.Equal("cscc-slack-team-id-0", aws.ToString(r.SlackTeamID))
	a.Equal("cscc-slack-team-name-0", aws.ToString(r.SlackTeamName))
	a.Equal("cscc-slack-channel-name-0", aws.ToString(r.SlackChannelName))
	a.Equal("cscc-state-0", aws.ToString(r.State))
	a.Equal(tagValue, r.Tags[tagKey])

	r = resources[1].(*ChatbotSlackChannelConfiguration)
	a.Equal("cscc-arn-1", aws.ToString(r.ARN))
	a.Equal("cscc-name-1", aws.ToString(r.Name))
	a.Equal("cscc-slack-team-id-1", aws.ToString(r.SlackTeamID))
	a.Equal("cscc-slack-team-name-1", aws.ToString(r.SlackTeamName))
	a.Equal("cscc-slack-channel-name-1", aws.ToString(r.SlackChannelName))
	a.Equal("cscc-state-1", aws.ToString(r.State))
	a.Equal(tagValue, r.Tags[tagKey])

	mockSvc.AssertExpectations(t)
}
