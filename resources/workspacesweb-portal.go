package resources

import (
	"context"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/workspacesweb"

	"github.com/ekristen/libnuke/pkg/registry"
	"github.com/ekristen/libnuke/pkg/resource"
	"github.com/ekristen/libnuke/pkg/types"

	"github.com/ekristen/aws-nuke/v3/pkg/nuke"
)

const WorkSpacesWebPortalResource = "WorkSpacesWebPortal"

// WorkSpacesWebClient is the subset of the Amazon WorkSpaces Secure Browser API used by the portal
// and settings handlers.
type WorkSpacesWebClient interface {
	ListPortals(ctx context.Context, params *workspacesweb.ListPortalsInput,
		optFns ...func(*workspacesweb.Options)) (*workspacesweb.ListPortalsOutput, error)
	DeletePortal(ctx context.Context, params *workspacesweb.DeletePortalInput,
		optFns ...func(*workspacesweb.Options)) (*workspacesweb.DeletePortalOutput, error)
	ListBrowserSettings(ctx context.Context, params *workspacesweb.ListBrowserSettingsInput,
		optFns ...func(*workspacesweb.Options)) (*workspacesweb.ListBrowserSettingsOutput, error)
	DeleteBrowserSettings(ctx context.Context, params *workspacesweb.DeleteBrowserSettingsInput,
		optFns ...func(*workspacesweb.Options)) (*workspacesweb.DeleteBrowserSettingsOutput, error)
	ListNetworkSettings(ctx context.Context, params *workspacesweb.ListNetworkSettingsInput,
		optFns ...func(*workspacesweb.Options)) (*workspacesweb.ListNetworkSettingsOutput, error)
	DeleteNetworkSettings(ctx context.Context, params *workspacesweb.DeleteNetworkSettingsInput,
		optFns ...func(*workspacesweb.Options)) (*workspacesweb.DeleteNetworkSettingsOutput, error)
	ListUserSettings(ctx context.Context, params *workspacesweb.ListUserSettingsInput,
		optFns ...func(*workspacesweb.Options)) (*workspacesweb.ListUserSettingsOutput, error)
	DeleteUserSettings(ctx context.Context, params *workspacesweb.DeleteUserSettingsInput,
		optFns ...func(*workspacesweb.Options)) (*workspacesweb.DeleteUserSettingsOutput, error)
	ListTrustStores(ctx context.Context, params *workspacesweb.ListTrustStoresInput,
		optFns ...func(*workspacesweb.Options)) (*workspacesweb.ListTrustStoresOutput, error)
	DeleteTrustStore(ctx context.Context, params *workspacesweb.DeleteTrustStoreInput,
		optFns ...func(*workspacesweb.Options)) (*workspacesweb.DeleteTrustStoreOutput, error)
	ListUserAccessLoggingSettings(ctx context.Context, params *workspacesweb.ListUserAccessLoggingSettingsInput,
		optFns ...func(*workspacesweb.Options)) (*workspacesweb.ListUserAccessLoggingSettingsOutput, error)
	DeleteUserAccessLoggingSettings(ctx context.Context, params *workspacesweb.DeleteUserAccessLoggingSettingsInput,
		optFns ...func(*workspacesweb.Options)) (*workspacesweb.DeleteUserAccessLoggingSettingsOutput, error)
	ListIpAccessSettings(ctx context.Context, params *workspacesweb.ListIpAccessSettingsInput,
		optFns ...func(*workspacesweb.Options)) (*workspacesweb.ListIpAccessSettingsOutput, error)
	DeleteIpAccessSettings(ctx context.Context, params *workspacesweb.DeleteIpAccessSettingsInput,
		optFns ...func(*workspacesweb.Options)) (*workspacesweb.DeleteIpAccessSettingsOutput, error)
	ListDataProtectionSettings(ctx context.Context, params *workspacesweb.ListDataProtectionSettingsInput,
		optFns ...func(*workspacesweb.Options)) (*workspacesweb.ListDataProtectionSettingsOutput, error)
	DeleteDataProtectionSettings(ctx context.Context, params *workspacesweb.DeleteDataProtectionSettingsInput,
		optFns ...func(*workspacesweb.Options)) (*workspacesweb.DeleteDataProtectionSettingsOutput, error)
	ListSessionLoggers(ctx context.Context, params *workspacesweb.ListSessionLoggersInput,
		optFns ...func(*workspacesweb.Options)) (*workspacesweb.ListSessionLoggersOutput, error)
	DeleteSessionLogger(ctx context.Context, params *workspacesweb.DeleteSessionLoggerInput,
		optFns ...func(*workspacesweb.Options)) (*workspacesweb.DeleteSessionLoggerOutput, error)
}

// newWorkSpacesWebClient returns the mock when one is set, otherwise a real client.
func newWorkSpacesWebClient(mockSvc WorkSpacesWebClient, opts *nuke.ListerOpts) WorkSpacesWebClient {
	if mockSvc != nil {
		return mockSvc
	}
	return workspacesweb.NewFromConfig(*opts.Config)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     WorkSpacesWebPortalResource,
		Scope:    nuke.Account,
		Resource: &WorkSpacesWebPortal{},
		Lister:   &WorkSpacesWebPortalLister{},
	})
}

type WorkSpacesWebPortalLister struct {
	mockSvc WorkSpacesWebClient
}

// List returns every web portal. A portal's identity provider belongs to it and is deleted together
// with it; the settings objects associated with a portal are separate resources that can only be
// deleted once the portal is gone.
func (l *WorkSpacesWebPortalLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)
	svc := newWorkSpacesWebClient(l.mockSvc, opts)

	var resources []resource.Resource

	paginator := workspacesweb.NewListPortalsPaginator(svc, &workspacesweb.ListPortalsInput{
		MaxResults: aws.Int32(100),
	})

	for paginator.HasMorePages() {
		resp, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for i := range resp.Portals {
			portal := &resp.Portals[i]
			resources = append(resources, &WorkSpacesWebPortal{
				svc:                svc,
				ARN:                portal.PortalArn,
				DisplayName:        portal.DisplayName,
				Status:             string(portal.PortalStatus),
				AuthenticationType: string(portal.AuthenticationType),
				InstanceType:       string(portal.InstanceType),
				Endpoint:           portal.PortalEndpoint,
				CreationDate:       portal.CreationDate,
			})
		}
	}

	return resources, nil
}

type WorkSpacesWebPortal struct {
	svc                WorkSpacesWebClient
	ARN                *string
	DisplayName        *string
	Status             string
	AuthenticationType string
	InstanceType       string
	Endpoint           *string
	CreationDate       *time.Time
}

func (r *WorkSpacesWebPortal) Remove(ctx context.Context) error {
	_, err := r.svc.DeletePortal(ctx, &workspacesweb.DeletePortalInput{
		PortalArn: r.ARN,
	})
	return err
}

func (r *WorkSpacesWebPortal) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *WorkSpacesWebPortal) String() string {
	if r.DisplayName != nil && *r.DisplayName != "" {
		return *r.DisplayName
	}
	return *r.ARN
}
