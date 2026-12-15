package resources

import (
	"context"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/workspacesweb"

	"github.com/ekristen/libnuke/pkg/registry"
	"github.com/ekristen/libnuke/pkg/resource"
	"github.com/ekristen/libnuke/pkg/types"

	"github.com/ekristen/aws-nuke/v3/pkg/nuke"
)

const WorkSpacesWebBrowserSettingsResource = "WorkSpacesWebBrowserSettings"

func init() {
	registry.Register(&registry.Registration{
		Name:     WorkSpacesWebBrowserSettingsResource,
		Scope:    nuke.Account,
		Resource: &WorkSpacesWebBrowserSettings{},
		Lister:   &WorkSpacesWebBrowserSettingsLister{},
		// Browser settings cannot be deleted while a portal is still associated with it.
		DependsOn: []string{
			WorkSpacesWebPortalResource,
		},
	})
}

type WorkSpacesWebBrowserSettingsLister struct {
	mockSvc WorkSpacesWebClient
}

func (l *WorkSpacesWebBrowserSettingsLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)
	svc := newWorkSpacesWebClient(l.mockSvc, opts)

	var resources []resource.Resource

	paginator := workspacesweb.NewListBrowserSettingsPaginator(svc, &workspacesweb.ListBrowserSettingsInput{
		MaxResults: aws.Int32(100),
	})

	for paginator.HasMorePages() {
		resp, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for i := range resp.BrowserSettings {
			item := &resp.BrowserSettings[i]
			resources = append(resources, &WorkSpacesWebBrowserSettings{
				svc: svc,
				ARN: item.BrowserSettingsArn,
			})
		}
	}

	return resources, nil
}

type WorkSpacesWebBrowserSettings struct {
	svc WorkSpacesWebClient
	ARN *string
}

func (r *WorkSpacesWebBrowserSettings) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteBrowserSettings(ctx, &workspacesweb.DeleteBrowserSettingsInput{
		BrowserSettingsArn: r.ARN,
	})
	return err
}

func (r *WorkSpacesWebBrowserSettings) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *WorkSpacesWebBrowserSettings) String() string {
	return *r.ARN
}
