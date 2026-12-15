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

const WorkSpacesWebIPAccessSettingsResource = "WorkSpacesWebIPAccessSettings"

func init() {
	registry.Register(&registry.Registration{
		Name:     WorkSpacesWebIPAccessSettingsResource,
		Scope:    nuke.Account,
		Resource: &WorkSpacesWebIPAccessSettings{},
		Lister:   &WorkSpacesWebIPAccessSettingsLister{},
		// IP access settings cannot be deleted while a portal is still associated with it.
		DependsOn: []string{
			WorkSpacesWebPortalResource,
		},
	})
}

type WorkSpacesWebIPAccessSettingsLister struct {
	mockSvc WorkSpacesWebClient
}

func (l *WorkSpacesWebIPAccessSettingsLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)
	svc := newWorkSpacesWebClient(l.mockSvc, opts)

	var resources []resource.Resource

	paginator := workspacesweb.NewListIpAccessSettingsPaginator(svc, &workspacesweb.ListIpAccessSettingsInput{
		MaxResults: aws.Int32(100),
	})

	for paginator.HasMorePages() {
		resp, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for i := range resp.IpAccessSettings {
			item := &resp.IpAccessSettings[i]
			resources = append(resources, &WorkSpacesWebIPAccessSettings{
				svc:          svc,
				ARN:          item.IpAccessSettingsArn,
				DisplayName:  item.DisplayName,
				CreationDate: item.CreationDate,
			})
		}
	}

	return resources, nil
}

type WorkSpacesWebIPAccessSettings struct {
	svc          WorkSpacesWebClient
	ARN          *string
	DisplayName  *string
	CreationDate *time.Time
}

func (r *WorkSpacesWebIPAccessSettings) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteIpAccessSettings(ctx, &workspacesweb.DeleteIpAccessSettingsInput{
		IpAccessSettingsArn: r.ARN,
	})
	return err
}

func (r *WorkSpacesWebIPAccessSettings) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *WorkSpacesWebIPAccessSettings) String() string {
	return *r.ARN
}
