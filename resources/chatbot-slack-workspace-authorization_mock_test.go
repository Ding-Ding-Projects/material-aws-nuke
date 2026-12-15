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

type mockChatbotSlackWorkspaceAuthorizationClient struct {
	mock.Mock
}

func (m *mockChatbotSlackWorkspaceAuthorizationClient) DescribeSlackWorkspaces(ctx context.Context,
	params *chatbot.DescribeSlackWorkspacesInput, _ ...func(*chatbot.Options),
) (*chatbot.DescribeSlackWorkspacesOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*chatbot.DescribeSlackWorkspacesOutput), args.Error(1)
}

func (m *mockChatbotSlackWorkspaceAuthorizationClient) DeleteSlackWorkspaceAuthorization(ctx context.Context,
	params *chatbot.DeleteSlackWorkspaceAuthorizationInput, _ ...func(*chatbot.Options),
) (*chatbot.DeleteSlackWorkspaceAuthorizationOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*chatbot.DeleteSlackWorkspaceAuthorizationOutput), args.Error(1)
}

func Test_ChatbotSlackWorkspaceAuthorization_Properties(t *testing.T) {
	a := assert.New(t)

	r := &ChatbotSlackWorkspaceAuthorization{
		TeamID:   ptr.String("cswa-team-id"),
		TeamName: ptr.String("cswa-team-name"),
		State:    ptr.String("cswa-state"),
	}

	props := r.Properties()

	a.Equal("cswa-team-id", props.Get("TeamID"))
	a.Equal("cswa-team-name", props.Get("TeamName"))
	a.Equal("cswa-state", props.Get("State"))
}

func Test_ChatbotSlackWorkspaceAuthorization_String(t *testing.T) {
	a := assert.New(t)

	r := &ChatbotSlackWorkspaceAuthorization{
		TeamName: ptr.String("cswa-team-name-string"),
	}

	a.Equal("cswa-team-name-string", r.String())
}

func Test_Mock_ChatbotSlackWorkspaceAuthorization_Remove(t *testing.T) {
	a := assert.New(t)

	mockSvc := new(mockChatbotSlackWorkspaceAuthorizationClient)

	r := &ChatbotSlackWorkspaceAuthorization{
		svc:    mockSvc,
		TeamID: ptr.String("cswa-team-id-remove"),
	}

	mockSvc.On("DeleteSlackWorkspaceAuthorization", mock.Anything, &chatbot.DeleteSlackWorkspaceAuthorizationInput{
		SlackTeamId: ptr.String("cswa-team-id-remove"),
	}).Return(&chatbot.DeleteSlackWorkspaceAuthorizationOutput{}, nil).Once()

	err := r.Remove(context.TODO())
	a.NoError(err)
	mockSvc.AssertExpectations(t)
}

func Test_Mock_ChatbotSlackWorkspaceAuthorization_Remove_AlreadyGone(t *testing.T) {
	a := assert.New(t)

	mockSvc := new(mockChatbotSlackWorkspaceAuthorizationClient)

	r := &ChatbotSlackWorkspaceAuthorization{
		svc:    mockSvc,
		TeamID: ptr.String("cswa-team-id-gone"),
	}

	notFound := &chatbottypes.ResourceNotFoundException{Message: ptr.String("not found")}
	mockSvc.On("DeleteSlackWorkspaceAuthorization", mock.Anything, mock.Anything).Return(
		(*chatbot.DeleteSlackWorkspaceAuthorizationOutput)(nil), notFound).Once()

	err := r.Remove(context.TODO())
	a.NoError(err)
	mockSvc.AssertExpectations(t)
}

func Test_Mock_ChatbotSlackWorkspaceAuthorization_List(t *testing.T) {
	a := assert.New(t)

	mockSvc := new(mockChatbotSlackWorkspaceAuthorizationClient)

	firstPage := mock.MatchedBy(func(in *chatbot.DescribeSlackWorkspacesInput) bool {
		return in.NextToken == nil
	})
	secondPage := mock.MatchedBy(func(in *chatbot.DescribeSlackWorkspacesInput) bool {
		return aws.ToString(in.NextToken) == "cswa-page-2"
	})

	page1 := &chatbot.DescribeSlackWorkspacesOutput{
		SlackWorkspaces: []chatbottypes.SlackWorkspace{
			{
				SlackTeamId:   ptr.String("cswa-team-id-0"),
				SlackTeamName: ptr.String("cswa-team-name-0"),
				State:         ptr.String("cswa-state-0"),
			},
		},
		NextToken: ptr.String("cswa-page-2"),
	}
	mockSvc.On("DescribeSlackWorkspaces", mock.Anything, firstPage).Return(page1, nil).Once()

	page2 := &chatbot.DescribeSlackWorkspacesOutput{
		SlackWorkspaces: []chatbottypes.SlackWorkspace{
			{
				SlackTeamId:   ptr.String("cswa-team-id-1"),
				SlackTeamName: ptr.String("cswa-team-name-1"),
				State:         ptr.String("cswa-state-1"),
			},
		},
	}
	mockSvc.On("DescribeSlackWorkspaces", mock.Anything, secondPage).Return(page2, nil).Once()

	lister := ChatbotSlackWorkspaceAuthorizationLister{mockSvc: mockSvc}

	resources, err := lister.List(context.TODO(), testListerOpts)
	a.NoError(err)
	a.Len(resources, 2)

	r := resources[0].(*ChatbotSlackWorkspaceAuthorization)
	a.Equal("cswa-team-id-0", aws.ToString(r.TeamID))
	a.Equal("cswa-team-name-0", aws.ToString(r.TeamName))
	a.Equal("cswa-state-0", aws.ToString(r.State))

	r = resources[1].(*ChatbotSlackWorkspaceAuthorization)
	a.Equal("cswa-team-id-1", aws.ToString(r.TeamID))
	a.Equal("cswa-team-name-1", aws.ToString(r.TeamName))
	a.Equal("cswa-state-1", aws.ToString(r.State))

	mockSvc.AssertExpectations(t)
}
