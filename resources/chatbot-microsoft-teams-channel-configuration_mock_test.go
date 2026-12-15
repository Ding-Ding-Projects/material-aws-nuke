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

type mockChatbotMicrosoftTeamsChannelConfigurationClient struct {
	mock.Mock
}

func (m *mockChatbotMicrosoftTeamsChannelConfigurationClient) ListMicrosoftTeamsChannelConfigurations(ctx context.Context,
	params *chatbot.ListMicrosoftTeamsChannelConfigurationsInput, _ ...func(*chatbot.Options),
) (*chatbot.ListMicrosoftTeamsChannelConfigurationsOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*chatbot.ListMicrosoftTeamsChannelConfigurationsOutput), args.Error(1)
}

func (m *mockChatbotMicrosoftTeamsChannelConfigurationClient) DeleteMicrosoftTeamsChannelConfiguration(ctx context.Context,
	params *chatbot.DeleteMicrosoftTeamsChannelConfigurationInput, _ ...func(*chatbot.Options),
) (*chatbot.DeleteMicrosoftTeamsChannelConfigurationOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*chatbot.DeleteMicrosoftTeamsChannelConfigurationOutput), args.Error(1)
}

func Test_ChatbotMicrosoftTeamsChannelConfiguration_Properties(t *testing.T) {
	a := assert.New(t)

	r := &ChatbotMicrosoftTeamsChannelConfiguration{
		ARN:         ptr.String("cmtcc-arn"),
		Name:        ptr.String("cmtcc-name"),
		TeamID:      ptr.String("cmtcc-team-id"),
		TeamName:    ptr.String("cmtcc-team-name"),
		ChannelName: ptr.String("cmtcc-channel-name"),
		State:       ptr.String("cmtcc-state"),
		Tags:        map[string]string{"cmtcc-tag": "cmtcc-tag-value"},
	}

	props := r.Properties()

	a.Equal("cmtcc-arn", props.Get("ARN"))
	a.Equal("cmtcc-name", props.Get("Name"))
	a.Equal("cmtcc-team-id", props.Get("TeamID"))
	a.Equal("cmtcc-team-name", props.Get("TeamName"))
	a.Equal("cmtcc-channel-name", props.Get("ChannelName"))
	a.Equal("cmtcc-state", props.Get("State"))
	a.Equal("cmtcc-tag-value", props.Get("tag:cmtcc-tag"))
}

func Test_ChatbotMicrosoftTeamsChannelConfiguration_String(t *testing.T) {
	a := assert.New(t)

	r := &ChatbotMicrosoftTeamsChannelConfiguration{
		Name: ptr.String("cmtcc-name-string"),
	}

	a.Equal("cmtcc-name-string", r.String())
}

func Test_Mock_ChatbotMicrosoftTeamsChannelConfiguration_Remove(t *testing.T) {
	a := assert.New(t)

	mockSvc := new(mockChatbotMicrosoftTeamsChannelConfigurationClient)

	r := &ChatbotMicrosoftTeamsChannelConfiguration{
		svc: mockSvc,
		ARN: ptr.String("cmtcc-arn-remove"),
	}

	mockSvc.On("DeleteMicrosoftTeamsChannelConfiguration", mock.Anything, &chatbot.DeleteMicrosoftTeamsChannelConfigurationInput{
		ChatConfigurationArn: ptr.String("cmtcc-arn-remove"),
	}).Return(&chatbot.DeleteMicrosoftTeamsChannelConfigurationOutput{}, nil).Once()

	err := r.Remove(context.TODO())
	a.NoError(err)
	mockSvc.AssertExpectations(t)
}

func Test_Mock_ChatbotMicrosoftTeamsChannelConfiguration_Remove_AlreadyGone(t *testing.T) {
	a := assert.New(t)

	mockSvc := new(mockChatbotMicrosoftTeamsChannelConfigurationClient)

	r := &ChatbotMicrosoftTeamsChannelConfiguration{
		svc: mockSvc,
		ARN: ptr.String("cmtcc-arn-gone"),
	}

	notFound := &chatbottypes.ResourceNotFoundException{Message: ptr.String("not found")}
	mockSvc.On("DeleteMicrosoftTeamsChannelConfiguration", mock.Anything, mock.Anything).Return(
		(*chatbot.DeleteMicrosoftTeamsChannelConfigurationOutput)(nil), notFound).Once()

	err := r.Remove(context.TODO())
	a.NoError(err)
	mockSvc.AssertExpectations(t)
}

func Test_Mock_ChatbotMicrosoftTeamsChannelConfiguration_List(t *testing.T) {
	a := assert.New(t)
	tagKey := "cmtcc-tag"
	tagValue := "cmtcc-tag-value"

	mockSvc := new(mockChatbotMicrosoftTeamsChannelConfigurationClient)

	firstPage := mock.MatchedBy(func(in *chatbot.ListMicrosoftTeamsChannelConfigurationsInput) bool {
		return in.NextToken == nil
	})
	secondPage := mock.MatchedBy(func(in *chatbot.ListMicrosoftTeamsChannelConfigurationsInput) bool {
		return aws.ToString(in.NextToken) == "cmtcc-page-2"
	})

	page1 := &chatbot.ListMicrosoftTeamsChannelConfigurationsOutput{
		TeamChannelConfigurations: []chatbottypes.TeamsChannelConfiguration{
			{
				ChatConfigurationArn: ptr.String("cmtcc-arn-0"),
				ConfigurationName:    ptr.String("cmtcc-name-0"),
				TeamId:               ptr.String("cmtcc-team-id-0"),
				TeamName:             ptr.String("cmtcc-team-name-0"),
				ChannelName:          ptr.String("cmtcc-channel-name-0"),
				State:                ptr.String("cmtcc-state-0"),
				Tags:                 []chatbottypes.Tag{{TagKey: ptr.String(tagKey), TagValue: ptr.String(tagValue)}},
			},
		},
		NextToken: ptr.String("cmtcc-page-2"),
	}
	mockSvc.On("ListMicrosoftTeamsChannelConfigurations", mock.Anything, firstPage).Return(page1, nil).Once()

	page2 := &chatbot.ListMicrosoftTeamsChannelConfigurationsOutput{
		TeamChannelConfigurations: []chatbottypes.TeamsChannelConfiguration{
			{
				ChatConfigurationArn: ptr.String("cmtcc-arn-1"),
				ConfigurationName:    ptr.String("cmtcc-name-1"),
				TeamId:               ptr.String("cmtcc-team-id-1"),
				TeamName:             ptr.String("cmtcc-team-name-1"),
				ChannelName:          ptr.String("cmtcc-channel-name-1"),
				State:                ptr.String("cmtcc-state-1"),
				Tags:                 []chatbottypes.Tag{{TagKey: ptr.String(tagKey), TagValue: ptr.String(tagValue)}},
			},
		},
	}
	mockSvc.On("ListMicrosoftTeamsChannelConfigurations", mock.Anything, secondPage).Return(page2, nil).Once()

	lister := ChatbotMicrosoftTeamsChannelConfigurationLister{mockSvc: mockSvc}

	resources, err := lister.List(context.TODO(), testListerOpts)
	a.NoError(err)
	a.Len(resources, 2)

	r := resources[0].(*ChatbotMicrosoftTeamsChannelConfiguration)
	a.Equal("cmtcc-arn-0", aws.ToString(r.ARN))
	a.Equal("cmtcc-name-0", aws.ToString(r.Name))
	a.Equal("cmtcc-team-id-0", aws.ToString(r.TeamID))
	a.Equal("cmtcc-team-name-0", aws.ToString(r.TeamName))
	a.Equal("cmtcc-channel-name-0", aws.ToString(r.ChannelName))
	a.Equal("cmtcc-state-0", aws.ToString(r.State))
	a.Equal(tagValue, r.Tags[tagKey])

	r = resources[1].(*ChatbotMicrosoftTeamsChannelConfiguration)
	a.Equal("cmtcc-arn-1", aws.ToString(r.ARN))
	a.Equal("cmtcc-name-1", aws.ToString(r.Name))
	a.Equal("cmtcc-team-id-1", aws.ToString(r.TeamID))
	a.Equal("cmtcc-team-name-1", aws.ToString(r.TeamName))
	a.Equal("cmtcc-channel-name-1", aws.ToString(r.ChannelName))
	a.Equal("cmtcc-state-1", aws.ToString(r.State))
	a.Equal(tagValue, r.Tags[tagKey])

	mockSvc.AssertExpectations(t)
}
