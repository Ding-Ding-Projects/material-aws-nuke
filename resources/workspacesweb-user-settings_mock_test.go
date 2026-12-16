package resources

import (
	"context"
	"testing"

	"github.com/gotidy/ptr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"github.com/aws/aws-sdk-go-v2/service/workspacesweb"
	workspaceswebtypes "github.com/aws/aws-sdk-go-v2/service/workspacesweb/types"
)

func Test_Mock_WorkSpacesWebUserSettings_List(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockWorkSpacesWebClient)

	mockSvc.On("ListUserSettings", mock.Anything,
		mock.MatchedBy(func(in *workspacesweb.ListUserSettingsInput) bool { return in.NextToken == nil })).
		Return(&workspacesweb.ListUserSettingsOutput{
			UserSettings: []workspaceswebtypes.UserSettingsSummary{{UserSettingsArn: ptr.String("arn:one")}},
			NextToken:    ptr.String(mockNextPageToken),
		}, nil).Once()
	mockSvc.On("ListUserSettings", mock.Anything,
		mock.MatchedBy(func(in *workspacesweb.ListUserSettingsInput) bool {
			return in.NextToken != nil && *in.NextToken == mockNextPageToken
		})).
		Return(&workspacesweb.ListUserSettingsOutput{
			UserSettings: []workspaceswebtypes.UserSettingsSummary{{UserSettingsArn: ptr.String("arn:two")}},
		}, nil).Once()

	lister := WorkSpacesWebUserSettingsLister{mockSvc: mockSvc}
	resources, err := lister.List(context.TODO(), testListerOpts)
	a.Nil(err)
	a.Len(resources, 2)
	a.Equal("arn:one", resources[0].(*WorkSpacesWebUserSettings).String())
	a.Equal("arn:two", resources[1].(*WorkSpacesWebUserSettings).String())
	mockSvc.AssertExpectations(t)
}

func Test_Mock_WorkSpacesWebUserSettings_Remove(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockWorkSpacesWebClient)

	mockSvc.On("DeleteUserSettings", mock.Anything, &workspacesweb.DeleteUserSettingsInput{
		UserSettingsArn: ptr.String("arn:one"),
	}).Return(&workspacesweb.DeleteUserSettingsOutput{}, nil)

	r := WorkSpacesWebUserSettings{svc: mockSvc, ARN: ptr.String("arn:one")}
	a.Nil(r.Remove(context.TODO()))
	mockSvc.AssertExpectations(t)
}

func Test_Mock_WorkSpacesWebUserSettings_Properties(t *testing.T) {
	a := assert.New(t)

	r := WorkSpacesWebUserSettings{ARN: ptr.String("arn:one")}

	props := r.Properties()
	a.Equal("arn:one", props.Get("ARN"))
	a.Equal("arn:one", r.String())
}
