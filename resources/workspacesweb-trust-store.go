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

const WorkSpacesWebTrustStoreResource = "WorkSpacesWebTrustStore"

func init() {
	registry.Register(&registry.Registration{
		Name:     WorkSpacesWebTrustStoreResource,
		Scope:    nuke.Account,
		Resource: &WorkSpacesWebTrustStore{},
		Lister:   &WorkSpacesWebTrustStoreLister{},
		// A trust store cannot be deleted while a portal is still associated with it.
		DependsOn: []string{
			WorkSpacesWebPortalResource,
		},
	})
}

type WorkSpacesWebTrustStoreLister struct {
	mockSvc WorkSpacesWebClient
}

func (l *WorkSpacesWebTrustStoreLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)
	svc := newWorkSpacesWebClient(l.mockSvc, opts)

	var resources []resource.Resource

	paginator := workspacesweb.NewListTrustStoresPaginator(svc, &workspacesweb.ListTrustStoresInput{
		MaxResults: aws.Int32(100),
	})

	for paginator.HasMorePages() {
		resp, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for i := range resp.TrustStores {
			item := &resp.TrustStores[i]
			resources = append(resources, &WorkSpacesWebTrustStore{
				svc: svc,
				ARN: item.TrustStoreArn,
			})
		}
	}

	return resources, nil
}

type WorkSpacesWebTrustStore struct {
	svc WorkSpacesWebClient
	ARN *string
}

func (r *WorkSpacesWebTrustStore) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteTrustStore(ctx, &workspacesweb.DeleteTrustStoreInput{
		TrustStoreArn: r.ARN,
	})
	return err
}

func (r *WorkSpacesWebTrustStore) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *WorkSpacesWebTrustStore) String() string {
	return *r.ARN
}
