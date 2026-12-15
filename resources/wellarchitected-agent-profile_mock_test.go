package resources

import (
	"context"
	"testing"
	"time"

	"github.com/gotidy/ptr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"github.com/aws/aws-sdk-go-v2/service/wellarchitected"
	watypes "github.com/aws/aws-sdk-go-v2/service/wellarchitected/types"

	libsettings "github.com/ekristen/libnuke/pkg/settings"
)

func Test_Mock_WellArchitectedAgentProfile_List(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockWellArchitectedClient)

	mockSvc.On("ListAgentProfiles", mock.Anything,
		mock.MatchedBy(func(in *wellarchitected.ListAgentProfilesInput) bool { return in.NextToken == nil })).
		Return(&wellarchitected.ListAgentProfilesOutput{
			Items: []watypes.AgentProfileSummary{
				{Arn: ptr.String("arn:agent-profile/one"), Name: ptr.String("one"),
					ProfileType: watypes.ProfileTypeStandard, DeletionProtection: ptr.Bool(true)},
			},
			NextToken: ptr.String(mockNextPageToken),
		}, nil).Once()
	mockSvc.On("ListAgentProfiles", mock.Anything,
		mock.MatchedBy(func(in *wellarchitected.ListAgentProfilesInput) bool {
			return in.NextToken != nil && *in.NextToken == mockNextPageToken
		})).
		Return(&wellarchitected.ListAgentProfilesOutput{
			Items: []watypes.AgentProfileSummary{
				{Arn: ptr.String("arn:agent-profile/two"), Name: ptr.String("two")},
			},
		}, nil).Once()

	lister := WellArchitectedAgentProfileLister{mockSvc: mockSvc}
	resources, err := lister.List(context.TODO(), testListerOpts)
	a.Nil(err)
	a.Len(resources, 2)
	a.Equal("one", resources[0].(*WellArchitectedAgentProfile).String())
	a.True(*resources[0].(*WellArchitectedAgentProfile).DeletionProtection)
	a.Equal("two", resources[1].(*WellArchitectedAgentProfile).String())
	mockSvc.AssertExpectations(t)
}

func Test_Mock_WellArchitectedAgentProfile_Remove(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockWellArchitectedClient)

	mockSvc.On("DeleteAgentProfile", mock.Anything, &wellarchitected.DeleteAgentProfileInput{
		ProfileArn: ptr.String("arn:agent-profile/one"),
	}).Return(&wellarchitected.DeleteAgentProfileOutput{}, nil)

	r := WellArchitectedAgentProfile{svc: mockSvc, ARN: ptr.String("arn:agent-profile/one"), Name: ptr.String("one"),
		DeletionProtection: ptr.Bool(true)}
	a.Nil(r.Remove(context.TODO()))
	mockSvc.AssertNotCalled(t, "UpdateAgentProfile", mock.Anything, mock.Anything)
	mockSvc.AssertExpectations(t)
}

func Test_Mock_WellArchitectedAgentProfile_Remove_DisableDeletionProtection(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockWellArchitectedClient)

	mockSvc.On("UpdateAgentProfile", mock.Anything, &wellarchitected.UpdateAgentProfileInput{
		ProfileArn:         ptr.String("arn:agent-profile/one"),
		DeletionProtection: ptr.Bool(false),
	}).Return(&wellarchitected.UpdateAgentProfileOutput{}, nil).Once()
	mockSvc.On("DeleteAgentProfile", mock.Anything, &wellarchitected.DeleteAgentProfileInput{
		ProfileArn: ptr.String("arn:agent-profile/one"),
	}).Return(&wellarchitected.DeleteAgentProfileOutput{}, nil).Once()

	r := WellArchitectedAgentProfile{svc: mockSvc, ARN: ptr.String("arn:agent-profile/one"), Name: ptr.String("one"),
		DeletionProtection: ptr.Bool(true)}
	r.Settings(&libsettings.Setting{"DisableDeletionProtection": true})
	a.Nil(r.Remove(context.TODO()))
	mockSvc.AssertExpectations(t)
}

func Test_Mock_WellArchitectedAgentProfile_Properties(t *testing.T) {
	a := assert.New(t)
	now := time.Now().UTC()

	r := WellArchitectedAgentProfile{
		ARN:                ptr.String("arn:agent-profile/one"),
		Name:               ptr.String("one"),
		DisplayName:        ptr.String("One"),
		ProfileType:        "STANDARD",
		DeletionProtection: ptr.Bool(true),
		CreatedAt:          &now,
	}

	props := r.Properties()
	a.Equal("arn:agent-profile/one", props.Get("ARN"))
	a.Equal("one", props.Get("Name"))
	a.Equal("One", props.Get("DisplayName"))
	a.Equal("STANDARD", props.Get("ProfileType"))
	a.Equal("true", props.Get("DeletionProtection"))
	a.Equal(now.Format(time.RFC3339), props.Get("CreatedAt"))
	a.Equal("one", r.String())
}
