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

const WorkSpacesWebDataProtectionSettingsResource = "WorkSpacesWebDataProtectionSettings"

func init() {
	registry.Register(&registry.Registration{
		Name:     WorkSpacesWebDataProtectionSettingsResource,
		Scope:    nuke.Account,
		Resource: &WorkSpacesWebDataProtectionSettings{},
		Lister:   &WorkSpacesWebDataProtectionSettingsLister{},
		// Data protection settings cannot be deleted while a portal is still associated with it.
		DependsOn: []string{
			WorkSpacesWebPortalResource,
		},
	})
}

type WorkSpacesWebDataProtectionSettingsLister struct {
	mockSvc WorkSpacesWebClient
}

func (l *WorkSpacesWebDataProtectionSettingsLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)
	svc := newWorkSpacesWebClient(l.mockSvc, opts)

	var resources []resource.Resource

	paginator := workspacesweb.NewListDataProtectionSettingsPaginator(svc, &workspacesweb.ListDataProtectionSettingsInput{
		MaxResults: aws.Int32(100),
	})

	for paginator.HasMorePages() {
		resp, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for i := range resp.DataProtectionSettings {
			item := &resp.DataProtectionSettings[i]
			resources = append(resources, &WorkSpacesWebDataProtectionSettings{
				svc:          svc,
				ARN:          item.DataProtectionSettingsArn,
				DisplayName:  item.DisplayName,
				CreationDate: item.CreationDate,
			})
		}
	}

	return resources, nil
}

type WorkSpacesWebDataProtectionSettings struct {
	svc          WorkSpacesWebClient
	ARN          *string
	DisplayName  *string
	CreationDate *time.Time
}

func (r *WorkSpacesWebDataProtectionSettings) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteDataProtectionSettings(ctx, &workspacesweb.DeleteDataProtectionSettingsInput{
		DataProtectionSettingsArn: r.ARN,
	})
	return err
}

func (r *WorkSpacesWebDataProtectionSettings) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *WorkSpacesWebDataProtectionSettings) String() string {
	return *r.ARN
}
