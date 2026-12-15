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

const WorkSpacesWebUserSettingsResource = "WorkSpacesWebUserSettings"

func init() {
	registry.Register(&registry.Registration{
		Name:     WorkSpacesWebUserSettingsResource,
		Scope:    nuke.Account,
		Resource: &WorkSpacesWebUserSettings{},
		Lister:   &WorkSpacesWebUserSettingsLister{},
		// User settings cannot be deleted while a portal is still associated with it.
		DependsOn: []string{
			WorkSpacesWebPortalResource,
		},
	})
}

type WorkSpacesWebUserSettingsLister struct {
	mockSvc WorkSpacesWebClient
}

func (l *WorkSpacesWebUserSettingsLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)
	svc := newWorkSpacesWebClient(l.mockSvc, opts)

	var resources []resource.Resource

	paginator := workspacesweb.NewListUserSettingsPaginator(svc, &workspacesweb.ListUserSettingsInput{
		MaxResults: aws.Int32(100),
	})

	for paginator.HasMorePages() {
		resp, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for i := range resp.UserSettings {
			item := &resp.UserSettings[i]
			resources = append(resources, &WorkSpacesWebUserSettings{
				svc: svc,
				ARN: item.UserSettingsArn,
			})
		}
	}

	return resources, nil
}

type WorkSpacesWebUserSettings struct {
	svc WorkSpacesWebClient
	ARN *string
}

func (r *WorkSpacesWebUserSettings) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteUserSettings(ctx, &workspacesweb.DeleteUserSettingsInput{
		UserSettingsArn: r.ARN,
	})
	return err
}

func (r *WorkSpacesWebUserSettings) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *WorkSpacesWebUserSettings) String() string {
	return *r.ARN
}
