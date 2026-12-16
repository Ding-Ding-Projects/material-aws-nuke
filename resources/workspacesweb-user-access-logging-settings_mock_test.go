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

func Test_Mock_WorkSpacesWebUserAccessLoggingSettings_List(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockWorkSpacesWebClient)

	mockSvc.On("ListUserAccessLoggingSettings", mock.Anything,
		mock.MatchedBy(func(in *workspacesweb.ListUserAccessLoggingSettingsInput) bool { return in.NextToken == nil })).
		Return(&workspacesweb.ListUserAccessLoggingSettingsOutput{
			UserAccessLoggingSettings: []workspaceswebtypes.UserAccessLoggingSettingsSummary{
				{UserAccessLoggingSettingsArn: ptr.String("arn:one"), KinesisStreamArn: ptr.String("arn:stream")},
			},
			NextToken: ptr.String(mockNextPageToken),
		}, nil).Once()
	mockSvc.On("ListUserAccessLoggingSettings", mock.Anything,
		mock.MatchedBy(func(in *workspacesweb.ListUserAccessLoggingSettingsInput) bool {
			return in.NextToken != nil && *in.NextToken == mockNextPageToken
		})).
		Return(&workspacesweb.ListUserAccessLoggingSettingsOutput{
			UserAccessLoggingSettings: []workspaceswebtypes.UserAccessLoggingSettingsSummary{{UserAccessLoggingSettingsArn: ptr.String("arn:two")}},
		}, nil).Once()

	lister := WorkSpacesWebUserAccessLoggingSettingsLister{mockSvc: mockSvc}
	resources, err := lister.List(context.TODO(), testListerOpts)
	a.Nil(err)
	a.Len(resources, 2)
	a.Equal("arn:one", resources[0].(*WorkSpacesWebUserAccessLoggingSettings).String())
	a.Equal("arn:two", resources[1].(*WorkSpacesWebUserAccessLoggingSettings).String())
	mockSvc.AssertExpectations(t)
}

func Test_Mock_WorkSpacesWebUserAccessLoggingSettings_Remove(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockWorkSpacesWebClient)

	mockSvc.On("DeleteUserAccessLoggingSettings", mock.Anything, &workspacesweb.DeleteUserAccessLoggingSettingsInput{
		UserAccessLoggingSettingsArn: ptr.String("arn:one"),
	}).Return(&workspacesweb.DeleteUserAccessLoggingSettingsOutput{}, nil)

	r := WorkSpacesWebUserAccessLoggingSettings{svc: mockSvc, ARN: ptr.String("arn:one")}
	a.Nil(r.Remove(context.TODO()))
	mockSvc.AssertExpectations(t)
}

func Test_Mock_WorkSpacesWebUserAccessLoggingSettings_Properties(t *testing.T) {
	a := assert.New(t)

	r := WorkSpacesWebUserAccessLoggingSettings{ARN: ptr.String("arn:one"), KinesisStreamARN: ptr.String("arn:stream")}

	props := r.Properties()
	a.Equal("arn:one", props.Get("ARN"))
	a.Equal("arn:stream", props.Get("KinesisStreamARN"))
	a.Equal("arn:one", r.String())
}
