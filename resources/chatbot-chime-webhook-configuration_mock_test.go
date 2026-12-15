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

type mockChatbotChimeWebhookConfigurationClient struct {
	mock.Mock
}

func (m *mockChatbotChimeWebhookConfigurationClient) DescribeChimeWebhookConfigurations(ctx context.Context,
	params *chatbot.DescribeChimeWebhookConfigurationsInput, _ ...func(*chatbot.Options),
) (*chatbot.DescribeChimeWebhookConfigurationsOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*chatbot.DescribeChimeWebhookConfigurationsOutput), args.Error(1)
}

func (m *mockChatbotChimeWebhookConfigurationClient) DeleteChimeWebhookConfiguration(ctx context.Context,
	params *chatbot.DeleteChimeWebhookConfigurationInput, _ ...func(*chatbot.Options),
) (*chatbot.DeleteChimeWebhookConfigurationOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*chatbot.DeleteChimeWebhookConfigurationOutput), args.Error(1)
}

func Test_ChatbotChimeWebhookConfiguration_Properties(t *testing.T) {
	a := assert.New(t)

	r := &ChatbotChimeWebhookConfiguration{
		ARN:         ptr.String("ccwc-arn"),
		Name:        ptr.String("ccwc-name"),
		Description: ptr.String("ccwc-description"),
		State:       ptr.String("ccwc-state"),
		Tags:        map[string]string{"ccwc-tag": "ccwc-tag-value"},
	}

	props := r.Properties()

	a.Equal("ccwc-arn", props.Get("ARN"))
	a.Equal("ccwc-name", props.Get("Name"))
	a.Equal("ccwc-description", props.Get("Description"))
	a.Equal("ccwc-state", props.Get("State"))
	a.Equal("ccwc-tag-value", props.Get("tag:ccwc-tag"))
}

func Test_ChatbotChimeWebhookConfiguration_String(t *testing.T) {
	a := assert.New(t)

	r := &ChatbotChimeWebhookConfiguration{
		Name: ptr.String("ccwc-name-string"),
	}

	a.Equal("ccwc-name-string", r.String())
}

func Test_Mock_ChatbotChimeWebhookConfiguration_Remove(t *testing.T) {
	a := assert.New(t)

	mockSvc := new(mockChatbotChimeWebhookConfigurationClient)

	r := &ChatbotChimeWebhookConfiguration{
		svc: mockSvc,
		ARN: ptr.String("ccwc-arn-remove"),
	}

	mockSvc.On("DeleteChimeWebhookConfiguration", mock.Anything, &chatbot.DeleteChimeWebhookConfigurationInput{
		ChatConfigurationArn: ptr.String("ccwc-arn-remove"),
	}).Return(&chatbot.DeleteChimeWebhookConfigurationOutput{}, nil).Once()

	err := r.Remove(context.TODO())
	a.NoError(err)
	mockSvc.AssertExpectations(t)
}

func Test_Mock_ChatbotChimeWebhookConfiguration_Remove_AlreadyGone(t *testing.T) {
	a := assert.New(t)

	mockSvc := new(mockChatbotChimeWebhookConfigurationClient)

	r := &ChatbotChimeWebhookConfiguration{
		svc: mockSvc,
		ARN: ptr.String("ccwc-arn-gone"),
	}

	notFound := &chatbottypes.ResourceNotFoundException{Message: ptr.String("not found")}
	mockSvc.On("DeleteChimeWebhookConfiguration", mock.Anything, mock.Anything).Return(
		(*chatbot.DeleteChimeWebhookConfigurationOutput)(nil), notFound).Once()

	err := r.Remove(context.TODO())
	a.NoError(err)
	mockSvc.AssertExpectations(t)
}

func Test_Mock_ChatbotChimeWebhookConfiguration_List(t *testing.T) {
	a := assert.New(t)
	tagKey := "ccwc-tag"
	tagValue := "ccwc-tag-value"

	mockSvc := new(mockChatbotChimeWebhookConfigurationClient)

	firstPage := mock.MatchedBy(func(in *chatbot.DescribeChimeWebhookConfigurationsInput) bool {
		return in.NextToken == nil
	})
	secondPage := mock.MatchedBy(func(in *chatbot.DescribeChimeWebhookConfigurationsInput) bool {
		return aws.ToString(in.NextToken) == "ccwc-page-2"
	})

	page1 := &chatbot.DescribeChimeWebhookConfigurationsOutput{
		WebhookConfigurations: []chatbottypes.ChimeWebhookConfiguration{
			{
				ChatConfigurationArn: ptr.String("ccwc-arn-0"),
				ConfigurationName:    ptr.String("ccwc-name-0"),
				WebhookDescription:   ptr.String("ccwc-description-0"),
				State:                ptr.String("ccwc-state-0"),
				Tags:                 []chatbottypes.Tag{{TagKey: ptr.String(tagKey), TagValue: ptr.String(tagValue)}},
			},
		},
		NextToken: ptr.String("ccwc-page-2"),
	}
	mockSvc.On("DescribeChimeWebhookConfigurations", mock.Anything, firstPage).Return(page1, nil).Once()

	page2 := &chatbot.DescribeChimeWebhookConfigurationsOutput{
		WebhookConfigurations: []chatbottypes.ChimeWebhookConfiguration{
			{
				ChatConfigurationArn: ptr.String("ccwc-arn-1"),
				ConfigurationName:    ptr.String("ccwc-name-1"),
				WebhookDescription:   ptr.String("ccwc-description-1"),
				State:                ptr.String("ccwc-state-1"),
				Tags:                 []chatbottypes.Tag{{TagKey: ptr.String(tagKey), TagValue: ptr.String(tagValue)}},
			},
		},
	}
	mockSvc.On("DescribeChimeWebhookConfigurations", mock.Anything, secondPage).Return(page2, nil).Once()

	lister := ChatbotChimeWebhookConfigurationLister{mockSvc: mockSvc}

	resources, err := lister.List(context.TODO(), testListerOpts)
	a.NoError(err)
	a.Len(resources, 2)

	r := resources[0].(*ChatbotChimeWebhookConfiguration)
	a.Equal("ccwc-arn-0", aws.ToString(r.ARN))
	a.Equal("ccwc-name-0", aws.ToString(r.Name))
	a.Equal("ccwc-description-0", aws.ToString(r.Description))
	a.Equal("ccwc-state-0", aws.ToString(r.State))
	a.Equal(tagValue, r.Tags[tagKey])

	r = resources[1].(*ChatbotChimeWebhookConfiguration)
	a.Equal("ccwc-arn-1", aws.ToString(r.ARN))
	a.Equal("ccwc-name-1", aws.ToString(r.Name))
	a.Equal("ccwc-description-1", aws.ToString(r.Description))
	a.Equal("ccwc-state-1", aws.ToString(r.State))
	a.Equal(tagValue, r.Tags[tagKey])

	mockSvc.AssertExpectations(t)
}
