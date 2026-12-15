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

type mockWorkSpacesWebClient struct {
	mock.Mock
}

func (m *mockWorkSpacesWebClient) ListPortals(ctx context.Context,
	params *workspacesweb.ListPortalsInput,
	_ ...func(*workspacesweb.Options)) (*workspacesweb.ListPortalsOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*workspacesweb.ListPortalsOutput), args.Error(1)
}

func (m *mockWorkSpacesWebClient) DeletePortal(ctx context.Context,
	params *workspacesweb.DeletePortalInput,
	_ ...func(*workspacesweb.Options)) (*workspacesweb.DeletePortalOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*workspacesweb.DeletePortalOutput), args.Error(1)
}

func (m *mockWorkSpacesWebClient) ListBrowserSettings(ctx context.Context,
	params *workspacesweb.ListBrowserSettingsInput,
	_ ...func(*workspacesweb.Options)) (*workspacesweb.ListBrowserSettingsOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*workspacesweb.ListBrowserSettingsOutput), args.Error(1)
}

func (m *mockWorkSpacesWebClient) DeleteBrowserSettings(ctx context.Context,
	params *workspacesweb.DeleteBrowserSettingsInput,
	_ ...func(*workspacesweb.Options)) (*workspacesweb.DeleteBrowserSettingsOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*workspacesweb.DeleteBrowserSettingsOutput), args.Error(1)
}

func (m *mockWorkSpacesWebClient) ListNetworkSettings(ctx context.Context,
	params *workspacesweb.ListNetworkSettingsInput,
	_ ...func(*workspacesweb.Options)) (*workspacesweb.ListNetworkSettingsOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*workspacesweb.ListNetworkSettingsOutput), args.Error(1)
}

func (m *mockWorkSpacesWebClient) DeleteNetworkSettings(ctx context.Context,
	params *workspacesweb.DeleteNetworkSettingsInput,
	_ ...func(*workspacesweb.Options)) (*workspacesweb.DeleteNetworkSettingsOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*workspacesweb.DeleteNetworkSettingsOutput), args.Error(1)
}

func (m *mockWorkSpacesWebClient) ListUserSettings(ctx context.Context,
	params *workspacesweb.ListUserSettingsInput,
	_ ...func(*workspacesweb.Options)) (*workspacesweb.ListUserSettingsOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*workspacesweb.ListUserSettingsOutput), args.Error(1)
}

func (m *mockWorkSpacesWebClient) DeleteUserSettings(ctx context.Context,
	params *workspacesweb.DeleteUserSettingsInput,
	_ ...func(*workspacesweb.Options)) (*workspacesweb.DeleteUserSettingsOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*workspacesweb.DeleteUserSettingsOutput), args.Error(1)
}

func (m *mockWorkSpacesWebClient) ListTrustStores(ctx context.Context,
	params *workspacesweb.ListTrustStoresInput,
	_ ...func(*workspacesweb.Options)) (*workspacesweb.ListTrustStoresOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*workspacesweb.ListTrustStoresOutput), args.Error(1)
}

func (m *mockWorkSpacesWebClient) DeleteTrustStore(ctx context.Context,
	params *workspacesweb.DeleteTrustStoreInput,
	_ ...func(*workspacesweb.Options)) (*workspacesweb.DeleteTrustStoreOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*workspacesweb.DeleteTrustStoreOutput), args.Error(1)
}

func (m *mockWorkSpacesWebClient) ListUserAccessLoggingSettings(ctx context.Context,
	params *workspacesweb.ListUserAccessLoggingSettingsInput,
	_ ...func(*workspacesweb.Options)) (*workspacesweb.ListUserAccessLoggingSettingsOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*workspacesweb.ListUserAccessLoggingSettingsOutput), args.Error(1)
}

func (m *mockWorkSpacesWebClient) DeleteUserAccessLoggingSettings(ctx context.Context,
	params *workspacesweb.DeleteUserAccessLoggingSettingsInput,
	_ ...func(*workspacesweb.Options)) (*workspacesweb.DeleteUserAccessLoggingSettingsOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*workspacesweb.DeleteUserAccessLoggingSettingsOutput), args.Error(1)
}

//nolint:staticcheck // the method name is fixed by the SDK client it mocks
func (m *mockWorkSpacesWebClient) ListIpAccessSettings(ctx context.Context,
	params *workspacesweb.ListIpAccessSettingsInput,
	_ ...func(*workspacesweb.Options)) (*workspacesweb.ListIpAccessSettingsOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*workspacesweb.ListIpAccessSettingsOutput), args.Error(1)
}

//nolint:staticcheck // the method name is fixed by the SDK client it mocks
func (m *mockWorkSpacesWebClient) DeleteIpAccessSettings(ctx context.Context,
	params *workspacesweb.DeleteIpAccessSettingsInput,
	_ ...func(*workspacesweb.Options)) (*workspacesweb.DeleteIpAccessSettingsOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*workspacesweb.DeleteIpAccessSettingsOutput), args.Error(1)
}

func (m *mockWorkSpacesWebClient) ListDataProtectionSettings(ctx context.Context,
	params *workspacesweb.ListDataProtectionSettingsInput,
	_ ...func(*workspacesweb.Options)) (*workspacesweb.ListDataProtectionSettingsOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*workspacesweb.ListDataProtectionSettingsOutput), args.Error(1)
}

func (m *mockWorkSpacesWebClient) DeleteDataProtectionSettings(ctx context.Context,
	params *workspacesweb.DeleteDataProtectionSettingsInput,
	_ ...func(*workspacesweb.Options)) (*workspacesweb.DeleteDataProtectionSettingsOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*workspacesweb.DeleteDataProtectionSettingsOutput), args.Error(1)
}

func (m *mockWorkSpacesWebClient) ListSessionLoggers(ctx context.Context,
	params *workspacesweb.ListSessionLoggersInput,
	_ ...func(*workspacesweb.Options)) (*workspacesweb.ListSessionLoggersOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*workspacesweb.ListSessionLoggersOutput), args.Error(1)
}

func (m *mockWorkSpacesWebClient) DeleteSessionLogger(ctx context.Context,
	params *workspacesweb.DeleteSessionLoggerInput,
	_ ...func(*workspacesweb.Options)) (*workspacesweb.DeleteSessionLoggerOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*workspacesweb.DeleteSessionLoggerOutput), args.Error(1)
}

func Test_Mock_WorkSpacesWebPortal_List(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockWorkSpacesWebClient)

	mockSvc.On("ListPortals", mock.Anything,
		mock.MatchedBy(func(in *workspacesweb.ListPortalsInput) bool { return in.NextToken == nil })).
		Return(&workspacesweb.ListPortalsOutput{
			Portals: []workspaceswebtypes.PortalSummary{
				{PortalArn: ptr.String("arn:portal/one"), DisplayName: ptr.String("one"),
					PortalStatus: workspaceswebtypes.PortalStatusActive},
			},
			NextToken: ptr.String(mockNextPageToken),
		}, nil).Once()
	mockSvc.On("ListPortals", mock.Anything,
		mock.MatchedBy(func(in *workspacesweb.ListPortalsInput) bool {
			return in.NextToken != nil && *in.NextToken == mockNextPageToken
		})).
		Return(&workspacesweb.ListPortalsOutput{
			Portals: []workspaceswebtypes.PortalSummary{
				{PortalArn: ptr.String("arn:portal/two"), PortalStatus: workspaceswebtypes.PortalStatusIncomplete},
			},
		}, nil).Once()

	lister := WorkSpacesWebPortalLister{mockSvc: mockSvc}
	resources, err := lister.List(context.TODO(), testListerOpts)
	a.Nil(err)
	a.Len(resources, 2)
	a.Equal("one", resources[0].(*WorkSpacesWebPortal).String())
	// A portal without a display name falls back to its ARN.
	a.Equal("arn:portal/two", resources[1].(*WorkSpacesWebPortal).String())
	mockSvc.AssertExpectations(t)
}

func Test_Mock_WorkSpacesWebPortal_Remove(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockWorkSpacesWebClient)

	mockSvc.On("DeletePortal", mock.Anything, &workspacesweb.DeletePortalInput{
		PortalArn: ptr.String("arn:portal/one"),
	}).Return(&workspacesweb.DeletePortalOutput{}, nil)

	r := WorkSpacesWebPortal{svc: mockSvc, ARN: ptr.String("arn:portal/one"), DisplayName: ptr.String("one")}
	a.Nil(r.Remove(context.TODO()))
	mockSvc.AssertExpectations(t)
}

func Test_Mock_WorkSpacesWebPortal_Properties(t *testing.T) {
	a := assert.New(t)
	now := time.Now().UTC()

	r := WorkSpacesWebPortal{
		ARN:                ptr.String("arn:portal/one"),
		DisplayName:        ptr.String("one"),
		Status:             "Active",
		AuthenticationType: "IAM_Identity_Center",
		InstanceType:       "standard.regular",
		Endpoint:           ptr.String("one.workspaces-web.com"),
		CreationDate:       &now,
	}

	props := r.Properties()
	a.Equal("arn:portal/one", props.Get("ARN"))
	a.Equal("one", props.Get("DisplayName"))
	a.Equal("Active", props.Get("Status"))
	a.Equal("IAM_Identity_Center", props.Get("AuthenticationType"))
	a.Equal("standard.regular", props.Get("InstanceType"))
	a.Equal("one.workspaces-web.com", props.Get("Endpoint"))
	a.Equal(now.Format(time.RFC3339), props.Get("CreationDate"))
	a.Equal("one", r.String())
}
