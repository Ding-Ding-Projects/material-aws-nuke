package resources

import (
	"context"
	"testing"
	"time"

	"github.com/gotidy/ptr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"github.com/aws/aws-sdk-go-v2/service/workspacesweb"
	workspaceswebtypes "github.com/aws/aws-sdk-go-v2/service/workspacesweb/types"
)

func Test_Mock_WorkSpacesWebDataProtectionSettings_List(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockWorkSpacesWebClient)

	mockSvc.On("ListDataProtectionSettings", mock.Anything,
		mock.MatchedBy(func(in *workspacesweb.ListDataProtectionSettingsInput) bool { return in.NextToken == nil })).
		Return(&workspacesweb.ListDataProtectionSettingsOutput{
			DataProtectionSettings: []workspaceswebtypes.DataProtectionSettingsSummary{
				{DataProtectionSettingsArn: ptr.String("arn:one"), DisplayName: ptr.String("one")},
			},
			NextToken: ptr.String(mockNextPageToken),
		}, nil).Once()
	mockSvc.On("ListDataProtectionSettings", mock.Anything,
		mock.MatchedBy(func(in *workspacesweb.ListDataProtectionSettingsInput) bool {
			return in.NextToken != nil && *in.NextToken == mockNextPageToken
		})).
		Return(&workspacesweb.ListDataProtectionSettingsOutput{
			DataProtectionSettings: []workspaceswebtypes.DataProtectionSettingsSummary{{DataProtectionSettingsArn: ptr.String("arn:two")}},
		}, nil).Once()

	lister := WorkSpacesWebDataProtectionSettingsLister{mockSvc: mockSvc}
	resources, err := lister.List(context.TODO(), testListerOpts)
	a.Nil(err)
	a.Len(resources, 2)
	a.Equal("arn:one", resources[0].(*WorkSpacesWebDataProtectionSettings).String())
	a.Equal("arn:two", resources[1].(*WorkSpacesWebDataProtectionSettings).String())
	mockSvc.AssertExpectations(t)
}

func Test_Mock_WorkSpacesWebDataProtectionSettings_Remove(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockWorkSpacesWebClient)

	mockSvc.On("DeleteDataProtectionSettings", mock.Anything, &workspacesweb.DeleteDataProtectionSettingsInput{
		DataProtectionSettingsArn: ptr.String("arn:one"),
	}).Return(&workspacesweb.DeleteDataProtectionSettingsOutput{}, nil)

	r := WorkSpacesWebDataProtectionSettings{svc: mockSvc, ARN: ptr.String("arn:one")}
	a.Nil(r.Remove(context.TODO()))
	mockSvc.AssertExpectations(t)
}

func Test_Mock_WorkSpacesWebDataProtectionSettings_Properties(t *testing.T) {
	a := assert.New(t)
	now := time.Now().UTC()

	r := WorkSpacesWebDataProtectionSettings{ARN: ptr.String("arn:one"), DisplayName: ptr.String("one"), CreationDate: &now}

	props := r.Properties()
	a.Equal("arn:one", props.Get("ARN"))
	a.Equal("one", props.Get("DisplayName"))
	a.Equal(now.Format(time.RFC3339), props.Get("CreationDate"))
	a.Equal("arn:one", r.String())
}
