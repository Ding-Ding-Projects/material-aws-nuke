package resources

import (
	"context"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/entityresolution"

	"github.com/ekristen/libnuke/pkg/registry"
	"github.com/ekristen/libnuke/pkg/resource"
	"github.com/ekristen/libnuke/pkg/types"

	"github.com/ekristen/aws-nuke/v3/pkg/nuke"
)

const EntityResolutionIDNamespaceResource = "EntityResolutionIDNamespace"

// EntityResolutionIDNamespaceClient is the interface for the entityresolution operations used by the Entity
// Resolution ID namespace lister and resource. It exists so the List and Remove paths can be exercised with a
// mock.
type EntityResolutionIDNamespaceClient interface {
	ListIdNamespaces(ctx context.Context, params *entityresolution.ListIdNamespacesInput,
		optFns ...func(*entityresolution.Options)) (*entityresolution.ListIdNamespacesOutput, error)
	ListTagsForResource(ctx context.Context, params *entityresolution.ListTagsForResourceInput,
		optFns ...func(*entityresolution.Options)) (*entityresolution.ListTagsForResourceOutput, error)
	DeleteIdNamespace(ctx context.Context, params *entityresolution.DeleteIdNamespaceInput,
		optFns ...func(*entityresolution.Options)) (*entityresolution.DeleteIdNamespaceOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     EntityResolutionIDNamespaceResource,
		Scope:    nuke.Account,
		Resource: &EntityResolutionIDNamespace{},
		Lister:   &EntityResolutionIDNamespaceLister{},
		DependsOn: []string{
			EntityResolutionIDMappingWorkflowResource,
		},
	})
}

type EntityResolutionIDNamespaceLister struct {
	mockSvc EntityResolutionIDNamespaceClient
}

func (l *EntityResolutionIDNamespaceLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc EntityResolutionIDNamespaceClient
	if l.mockSvc != nil {
		svc = l.mockSvc
	} else {
		svc = entityresolution.NewFromConfig(*opts.Config)
	}

	var resources []resource.Resource

	params := &entityresolution.ListIdNamespacesInput{}
	paginator := entityresolution.NewListIdNamespacesPaginator(svc, params)

	for paginator.HasMorePages() {
		resp, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for i := range resp.IdNamespaceSummaries {
			item := &resp.IdNamespaceSummaries[i]
			tags := map[string]string{}
			tagsResp, err := svc.ListTagsForResource(ctx, &entityresolution.ListTagsForResourceInput{
				ResourceArn: item.IdNamespaceArn,
			})
			if err != nil {
				opts.Logger.WithError(err).Warnf("unable to fetch tags for Entity Resolution ID namespace: %s",
					aws.ToString(item.IdNamespaceArn))
			} else {
				for k, v := range tagsResp.Tags {
					tags[k] = v
				}
			}

			resources = append(resources, &EntityResolutionIDNamespace{
				svc:       svc,
				Name:      item.IdNamespaceName,
				ARN:       item.IdNamespaceArn,
				Type:      string(item.Type),
				CreatedAt: item.CreatedAt,
				Tags:      tags,
			})
		}
	}

	return resources, nil
}

// EntityResolutionIDNamespace represents an Entity Resolution ID namespace.
type EntityResolutionIDNamespace struct {
	svc       EntityResolutionIDNamespaceClient
	Name      *string
	ARN       *string
	Type      string
	CreatedAt *time.Time
	Tags      map[string]string
}

func (r *EntityResolutionIDNamespace) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteIdNamespace(ctx, &entityresolution.DeleteIdNamespaceInput{
		IdNamespaceName: r.Name,
	})
	return err
}

func (r *EntityResolutionIDNamespace) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *EntityResolutionIDNamespace) String() string {
	return aws.ToString(r.Name)
}
