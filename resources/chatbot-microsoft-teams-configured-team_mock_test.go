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

type mockChatbotMicrosoftTeamsConfiguredTeamClient struct {
	mock.Mock
}

func (m *mockChatbotMicrosoftTeamsConfiguredTeamClient) ListMicrosoftTeamsConfiguredTeams(ctx context.Context,
	params *chatbot.ListMicrosoftTeamsConfiguredTeamsInput, _ ...func(*chatbot.Options),
) (*chatbot.ListMicrosoftTeamsConfiguredTeamsOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*chatbot.ListMicrosoftTeamsConfiguredTeamsOutput), args.Error(1)
}

func (m *mockChatbotMicrosoftTeamsConfiguredTeamClient) DeleteMicrosoftTeamsConfiguredTeam(ctx context.Context,
	params *chatbot.DeleteMicrosoftTeamsConfiguredTeamInput, _ ...func(*chatbot.Options),
) (*chatbot.DeleteMicrosoftTeamsConfiguredTeamOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*chatbot.DeleteMicrosoftTeamsConfiguredTeamOutput), args.Error(1)
}

func Test_ChatbotMicrosoftTeamsConfiguredTeam_Properties(t *testing.T) {
	a := assert.New(t)

	r := &ChatbotMicrosoftTeamsConfiguredTeam{
		TeamID:   ptr.String("cmtct-team-id"),
		TeamName: ptr.String("cmtct-team-name"),
		TenantID: ptr.String("cmtct-tenant-id"),
		State:    ptr.String("cmtct-state"),
	}

	props := r.Properties()

	a.Equal("cmtct-team-id", props.Get("TeamID"))
	a.Equal("cmtct-team-name", props.Get("TeamName"))
	a.Equal("cmtct-tenant-id", props.Get("TenantID"))
	a.Equal("cmtct-state", props.Get("State"))
}

func Test_ChatbotMicrosoftTeamsConfiguredTeam_String(t *testing.T) {
	a := assert.New(t)

	r := &ChatbotMicrosoftTeamsConfiguredTeam{
		TeamName: ptr.String("cmtct-team-name-string"),
	}

	a.Equal("cmtct-team-name-string", r.String())
}

func Test_Mock_ChatbotMicrosoftTeamsConfiguredTeam_Remove(t *testing.T) {
	a := assert.New(t)

	mockSvc := new(mockChatbotMicrosoftTeamsConfiguredTeamClient)

	r := &ChatbotMicrosoftTeamsConfiguredTeam{
		svc:    mockSvc,
		TeamID: ptr.String("cmtct-team-id-remove"),
	}

	mockSvc.On("DeleteMicrosoftTeamsConfiguredTeam", mock.Anything, &chatbot.DeleteMicrosoftTeamsConfiguredTeamInput{
		TeamId: ptr.String("cmtct-team-id-remove"),
	}).Return(&chatbot.DeleteMicrosoftTeamsConfiguredTeamOutput{}, nil).Once()

	err := r.Remove(context.TODO())
	a.NoError(err)
	mockSvc.AssertExpectations(t)
}

func Test_Mock_ChatbotMicrosoftTeamsConfiguredTeam_Remove_AlreadyGone(t *testing.T) {
	a := assert.New(t)

	mockSvc := new(mockChatbotMicrosoftTeamsConfiguredTeamClient)

	r := &ChatbotMicrosoftTeamsConfiguredTeam{
		svc:    mockSvc,
		TeamID: ptr.String("cmtct-team-id-gone"),
	}

	notFound := &chatbottypes.ResourceNotFoundException{Message: ptr.String("not found")}
	mockSvc.On("DeleteMicrosoftTeamsConfiguredTeam", mock.Anything, mock.Anything).Return(
		(*chatbot.DeleteMicrosoftTeamsConfiguredTeamOutput)(nil), notFound).Once()

	err := r.Remove(context.TODO())
	a.NoError(err)
	mockSvc.AssertExpectations(t)
}

func Test_Mock_ChatbotMicrosoftTeamsConfiguredTeam_List(t *testing.T) {
	a := assert.New(t)

	mockSvc := new(mockChatbotMicrosoftTeamsConfiguredTeamClient)

	firstPage := mock.MatchedBy(func(in *chatbot.ListMicrosoftTeamsConfiguredTeamsInput) bool {
		return in.NextToken == nil
	})
	secondPage := mock.MatchedBy(func(in *chatbot.ListMicrosoftTeamsConfiguredTeamsInput) bool {
		return aws.ToString(in.NextToken) == "cmtct-page-2"
	})

	page1 := &chatbot.ListMicrosoftTeamsConfiguredTeamsOutput{
		ConfiguredTeams: []chatbottypes.ConfiguredTeam{
			{
				TeamId:   ptr.String("cmtct-team-id-0"),
				TeamName: ptr.String("cmtct-team-name-0"),
				TenantId: ptr.String("cmtct-tenant-id-0"),
				State:    ptr.String("cmtct-state-0"),
			},
		},
		NextToken: ptr.String("cmtct-page-2"),
	}
	mockSvc.On("ListMicrosoftTeamsConfiguredTeams", mock.Anything, firstPage).Return(page1, nil).Once()

	page2 := &chatbot.ListMicrosoftTeamsConfiguredTeamsOutput{
		ConfiguredTeams: []chatbottypes.ConfiguredTeam{
			{
				TeamId:   ptr.String("cmtct-team-id-1"),
				TeamName: ptr.String("cmtct-team-name-1"),
				TenantId: ptr.String("cmtct-tenant-id-1"),
				State:    ptr.String("cmtct-state-1"),
			},
		},
	}
	mockSvc.On("ListMicrosoftTeamsConfiguredTeams", mock.Anything, secondPage).Return(page2, nil).Once()

	lister := ChatbotMicrosoftTeamsConfiguredTeamLister{mockSvc: mockSvc}

	resources, err := lister.List(context.TODO(), testListerOpts)
	a.NoError(err)
	a.Len(resources, 2)

	r := resources[0].(*ChatbotMicrosoftTeamsConfiguredTeam)
	a.Equal("cmtct-team-id-0", aws.ToString(r.TeamID))
	a.Equal("cmtct-team-name-0", aws.ToString(r.TeamName))
	a.Equal("cmtct-tenant-id-0", aws.ToString(r.TenantID))
	a.Equal("cmtct-state-0", aws.ToString(r.State))

	r = resources[1].(*ChatbotMicrosoftTeamsConfiguredTeam)
	a.Equal("cmtct-team-id-1", aws.ToString(r.TeamID))
	a.Equal("cmtct-team-name-1", aws.ToString(r.TeamName))
	a.Equal("cmtct-tenant-id-1", aws.ToString(r.TenantID))
	a.Equal("cmtct-state-1", aws.ToString(r.State))

	mockSvc.AssertExpectations(t)
}
