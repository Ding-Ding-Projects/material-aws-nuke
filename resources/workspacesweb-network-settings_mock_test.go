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

func Test_Mock_WorkSpacesWebNetworkSettings_List(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockWorkSpacesWebClient)

	mockSvc.On("ListNetworkSettings", mock.Anything,
		mock.MatchedBy(func(in *workspacesweb.ListNetworkSettingsInput) bool { return in.NextToken == nil })).
		Return(&workspacesweb.ListNetworkSettingsOutput{
			NetworkSettings: []workspaceswebtypes.NetworkSettingsSummary{{NetworkSettingsArn: ptr.String("arn:one"), VpcId: ptr.String("vpc-1")}},
			NextToken:       ptr.String(mockNextPageToken),
		}, nil).Once()
	mockSvc.On("ListNetworkSettings", mock.Anything,
		mock.MatchedBy(func(in *workspacesweb.ListNetworkSettingsInput) bool {
			return in.NextToken != nil && *in.NextToken == mockNextPageToken
		})).
		Return(&workspacesweb.ListNetworkSettingsOutput{
			NetworkSettings: []workspaceswebtypes.NetworkSettingsSummary{{NetworkSettingsArn: ptr.String("arn:two")}},
		}, nil).Once()

	lister := WorkSpacesWebNetworkSettingsLister{mockSvc: mockSvc}
	resources, err := lister.List(context.TODO(), testListerOpts)
	a.Nil(err)
	a.Len(resources, 2)
	a.Equal("arn:one", resources[0].(*WorkSpacesWebNetworkSettings).String())
	a.Equal("arn:two", resources[1].(*WorkSpacesWebNetworkSettings).String())
	mockSvc.AssertExpectations(t)
}

func Test_Mock_WorkSpacesWebNetworkSettings_Remove(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockWorkSpacesWebClient)

	mockSvc.On("DeleteNetworkSettings", mock.Anything, &workspacesweb.DeleteNetworkSettingsInput{
		NetworkSettingsArn: ptr.String("arn:one"),
	}).Return(&workspacesweb.DeleteNetworkSettingsOutput{}, nil)

	r := WorkSpacesWebNetworkSettings{svc: mockSvc, ARN: ptr.String("arn:one")}
	a.Nil(r.Remove(context.TODO()))
	mockSvc.AssertExpectations(t)
}

func Test_Mock_WorkSpacesWebNetworkSettings_Properties(t *testing.T) {
	a := assert.New(t)

	r := WorkSpacesWebNetworkSettings{ARN: ptr.String("arn:one"), VpcID: ptr.String("vpc-1")}

	props := r.Properties()
	a.Equal("arn:one", props.Get("ARN"))
	a.Equal("vpc-1", props.Get("VpcID"))
	a.Equal("arn:one", r.String())
}
