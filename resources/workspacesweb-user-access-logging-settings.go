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

const WorkSpacesWebUserAccessLoggingSettingsResource = "WorkSpacesWebUserAccessLoggingSettings"

func init() {
	registry.Register(&registry.Registration{
		Name:     WorkSpacesWebUserAccessLoggingSettingsResource,
		Scope:    nuke.Account,
		Resource: &WorkSpacesWebUserAccessLoggingSettings{},
		Lister:   &WorkSpacesWebUserAccessLoggingSettingsLister{},
		// User access logging settings cannot be deleted while a portal is still associated with it.
		DependsOn: []string{
			WorkSpacesWebPortalResource,
		},
	})
}

type WorkSpacesWebUserAccessLoggingSettingsLister struct {
	mockSvc WorkSpacesWebClient
}

func (l *WorkSpacesWebUserAccessLoggingSettingsLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)
	svc := newWorkSpacesWebClient(l.mockSvc, opts)

	var resources []resource.Resource

	paginator := workspacesweb.NewListUserAccessLoggingSettingsPaginator(svc, &workspacesweb.ListUserAccessLoggingSettingsInput{
		MaxResults: aws.Int32(100),
	})

	for paginator.HasMorePages() {
		resp, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for i := range resp.UserAccessLoggingSettings {
			item := &resp.UserAccessLoggingSettings[i]
			resources = append(resources, &WorkSpacesWebUserAccessLoggingSettings{
				svc:              svc,
				ARN:              item.UserAccessLoggingSettingsArn,
				KinesisStreamARN: item.KinesisStreamArn,
			})
		}
	}

	return resources, nil
}

type WorkSpacesWebUserAccessLoggingSettings struct {
	svc              WorkSpacesWebClient
	ARN              *string
	KinesisStreamARN *string
}

func (r *WorkSpacesWebUserAccessLoggingSettings) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteUserAccessLoggingSettings(ctx, &workspacesweb.DeleteUserAccessLoggingSettingsInput{
		UserAccessLoggingSettingsArn: r.ARN,
	})
	return err
}

func (r *WorkSpacesWebUserAccessLoggingSettings) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *WorkSpacesWebUserAccessLoggingSettings) String() string {
	return *r.ARN
}
