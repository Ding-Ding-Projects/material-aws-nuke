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

const WorkSpacesWebNetworkSettingsResource = "WorkSpacesWebNetworkSettings"

func init() {
	registry.Register(&registry.Registration{
		Name:     WorkSpacesWebNetworkSettingsResource,
		Scope:    nuke.Account,
		Resource: &WorkSpacesWebNetworkSettings{},
		Lister:   &WorkSpacesWebNetworkSettingsLister{},
		// Network settings cannot be deleted while a portal is still associated with it.
		DependsOn: []string{
			WorkSpacesWebPortalResource,
		},
	})
}

type WorkSpacesWebNetworkSettingsLister struct {
	mockSvc WorkSpacesWebClient
}

func (l *WorkSpacesWebNetworkSettingsLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)
	svc := newWorkSpacesWebClient(l.mockSvc, opts)

	var resources []resource.Resource

	paginator := workspacesweb.NewListNetworkSettingsPaginator(svc, &workspacesweb.ListNetworkSettingsInput{
		MaxResults: aws.Int32(100),
	})

	for paginator.HasMorePages() {
		resp, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for i := range resp.NetworkSettings {
			item := &resp.NetworkSettings[i]
			resources = append(resources, &WorkSpacesWebNetworkSettings{
				svc:   svc,
				ARN:   item.NetworkSettingsArn,
				VpcID: item.VpcId,
			})
		}
	}

	return resources, nil
}

type WorkSpacesWebNetworkSettings struct {
	svc   WorkSpacesWebClient
	ARN   *string
	VpcID *string
}

func (r *WorkSpacesWebNetworkSettings) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteNetworkSettings(ctx, &workspacesweb.DeleteNetworkSettingsInput{
		NetworkSettingsArn: r.ARN,
	})
	return err
}

func (r *WorkSpacesWebNetworkSettings) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *WorkSpacesWebNetworkSettings) String() string {
	return *r.ARN
}
