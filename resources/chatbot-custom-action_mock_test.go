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

type mockChatbotCustomActionClient struct {
	mock.Mock
}

func (m *mockChatbotCustomActionClient) ListCustomActions(ctx context.Context,
	params *chatbot.ListCustomActionsInput, _ ...func(*chatbot.Options),
) (*chatbot.ListCustomActionsOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*chatbot.ListCustomActionsOutput), args.Error(1)
}

func (m *mockChatbotCustomActionClient) ListTagsForResource(ctx context.Context,
	params *chatbot.ListTagsForResourceInput, _ ...func(*chatbot.Options),
) (*chatbot.ListTagsForResourceOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*chatbot.ListTagsForResourceOutput), args.Error(1)
}

func (m *mockChatbotCustomActionClient) DeleteCustomAction(ctx context.Context,
	params *chatbot.DeleteCustomActionInput, _ ...func(*chatbot.Options),
) (*chatbot.DeleteCustomActionOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*chatbot.DeleteCustomActionOutput), args.Error(1)
}

func Test_ChatbotCustomAction_Properties(t *testing.T) {
	a := assert.New(t)

	r := &ChatbotCustomAction{
		ARN:  ptr.String("cca-arn"),
		Tags: map[string]string{"cca-tag": "cca-tag-value"},
	}

	props := r.Properties()

	a.Equal("cca-arn", props.Get("ARN"))
	a.Equal("cca-tag-value", props.Get("tag:cca-tag"))
}

func Test_ChatbotCustomAction_String(t *testing.T) {
	a := assert.New(t)

	r := &ChatbotCustomAction{
		ARN: ptr.String("cca-arn-string"),
	}

	a.Equal("cca-arn-string", r.String())
}

func Test_Mock_ChatbotCustomAction_Remove(t *testing.T) {
	a := assert.New(t)

	mockSvc := new(mockChatbotCustomActionClient)

	r := &ChatbotCustomAction{
		svc: mockSvc,
		ARN: ptr.String("cca-arn-remove"),
	}

	mockSvc.On("DeleteCustomAction", mock.Anything, &chatbot.DeleteCustomActionInput{
		CustomActionArn: ptr.String("cca-arn-remove"),
	}).Return(&chatbot.DeleteCustomActionOutput{}, nil).Once()

	err := r.Remove(context.TODO())
	a.NoError(err)
	mockSvc.AssertExpectations(t)
}

func Test_Mock_ChatbotCustomAction_Remove_AlreadyGone(t *testing.T) {
	a := assert.New(t)

	mockSvc := new(mockChatbotCustomActionClient)

	r := &ChatbotCustomAction{
		svc: mockSvc,
		ARN: ptr.String("cca-arn-gone"),
	}

	notFound := &chatbottypes.ResourceNotFoundException{Message: ptr.String("not found")}
	mockSvc.On("DeleteCustomAction", mock.Anything, mock.Anything).Return(
		(*chatbot.DeleteCustomActionOutput)(nil), notFound).Once()

	err := r.Remove(context.TODO())
	a.NoError(err)
	mockSvc.AssertExpectations(t)
}

func Test_Mock_ChatbotCustomAction_List(t *testing.T) {
	a := assert.New(t)
	tagKey := "cca-tag"
	tagValue := "cca-tag-value"

	mockSvc := new(mockChatbotCustomActionClient)

	firstPage := mock.MatchedBy(func(in *chatbot.ListCustomActionsInput) bool {
		return in.NextToken == nil
	})
	secondPage := mock.MatchedBy(func(in *chatbot.ListCustomActionsInput) bool {
		return aws.ToString(in.NextToken) == "cca-page-2"
	})

	page1 := &chatbot.ListCustomActionsOutput{
		CustomActions: []string{
			"arn:aws:chatbot::012345678901:custom-action/action-0",
		},
		NextToken: ptr.String("cca-page-2"),
	}
	mockSvc.On("ListCustomActions", mock.Anything, firstPage).Return(page1, nil).Once()

	page2 := &chatbot.ListCustomActionsOutput{
		CustomActions: []string{
			"arn:aws:chatbot::012345678901:custom-action/action-1",
		},
	}
	mockSvc.On("ListCustomActions", mock.Anything, secondPage).Return(page2, nil).Once()

	mockSvc.On("ListTagsForResource", mock.Anything, mock.Anything).Return(&chatbot.ListTagsForResourceOutput{
		Tags: []chatbottypes.Tag{
			{TagKey: ptr.String(tagKey), TagValue: ptr.String(tagValue)},
		},
	}, nil)

	lister := ChatbotCustomActionLister{mockSvc: mockSvc}

	resources, err := lister.List(context.TODO(), testListerOpts)
	a.NoError(err)
	a.Len(resources, 2)

	r := resources[0].(*ChatbotCustomAction)
	a.Equal("arn:aws:chatbot::012345678901:custom-action/action-0", aws.ToString(r.ARN))
	a.Equal(tagValue, r.Tags[tagKey])

	r = resources[1].(*ChatbotCustomAction)
	a.Equal("arn:aws:chatbot::012345678901:custom-action/action-1", aws.ToString(r.ARN))
	a.Equal(tagValue, r.Tags[tagKey])

	mockSvc.AssertExpectations(t)
}
