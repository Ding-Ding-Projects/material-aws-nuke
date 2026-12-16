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

func Test_Mock_WorkSpacesWebBrowserSettings_List(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockWorkSpacesWebClient)

	mockSvc.On("ListBrowserSettings", mock.Anything,
		mock.MatchedBy(func(in *workspacesweb.ListBrowserSettingsInput) bool { return in.NextToken == nil })).
		Return(&workspacesweb.ListBrowserSettingsOutput{
			BrowserSettings: []workspaceswebtypes.BrowserSettingsSummary{{BrowserSettingsArn: ptr.String("arn:one")}},
			NextToken:       ptr.String(mockNextPageToken),
		}, nil).Once()
	mockSvc.On("ListBrowserSettings", mock.Anything,
		mock.MatchedBy(func(in *workspacesweb.ListBrowserSettingsInput) bool {
			return in.NextToken != nil && *in.NextToken == mockNextPageToken
		})).
		Return(&workspacesweb.ListBrowserSettingsOutput{
			BrowserSettings: []workspaceswebtypes.BrowserSettingsSummary{{BrowserSettingsArn: ptr.String("arn:two")}},
		}, nil).Once()

	lister := WorkSpacesWebBrowserSettingsLister{mockSvc: mockSvc}
	resources, err := lister.List(context.TODO(), testListerOpts)
	a.Nil(err)
	a.Len(resources, 2)
	a.Equal("arn:one", resources[0].(*WorkSpacesWebBrowserSettings).String())
	a.Equal("arn:two", resources[1].(*WorkSpacesWebBrowserSettings).String())
	mockSvc.AssertExpectations(t)
}

func Test_Mock_WorkSpacesWebBrowserSettings_Remove(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockWorkSpacesWebClient)

	mockSvc.On("DeleteBrowserSettings", mock.Anything, &workspacesweb.DeleteBrowserSettingsInput{
		BrowserSettingsArn: ptr.String("arn:one"),
	}).Return(&workspacesweb.DeleteBrowserSettingsOutput{}, nil)

	r := WorkSpacesWebBrowserSettings{svc: mockSvc, ARN: ptr.String("arn:one")}
	a.Nil(r.Remove(context.TODO()))
	mockSvc.AssertExpectations(t)
}

func Test_Mock_WorkSpacesWebBrowserSettings_Properties(t *testing.T) {
	a := assert.New(t)

	r := WorkSpacesWebBrowserSettings{ARN: ptr.String("arn:one")}

	props := r.Properties()
	a.Equal("arn:one", props.Get("ARN"))
	a.Equal("arn:one", r.String())
}
