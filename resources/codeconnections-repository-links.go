package resources

import (
	"context"

	"github.com/aws/aws-sdk-go-v2/service/codeconnections"

	"github.com/ekristen/libnuke/pkg/registry"
	"github.com/ekristen/libnuke/pkg/resource"
	"github.com/ekristen/libnuke/pkg/types"

	"github.com/ekristen/aws-nuke/v3/pkg/nuke"
)

const CodeConnectionsRepositoryLinkResource = "CodeConnectionsRepositoryLink"

// CodeConnectionsRepositoryLinkClient is the subset of the CodeConnections API used by the
// repository link lister and resource, so both can be exercised with a mock.
type CodeConnectionsRepositoryLinkClient interface {
	ListRepositoryLinks(ctx context.Context, params *codeconnections.ListRepositoryLinksInput,
		optFns ...func(*codeconnections.Options)) (*codeconnections.ListRepositoryLinksOutput, error)
	DeleteRepositoryLink(ctx context.Context, params *codeconnections.DeleteRepositoryLinkInput,
		optFns ...func(*codeconnections.Options)) (*codeconnections.DeleteRepositoryLinkOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     CodeConnectionsRepositoryLinkResource,
		Scope:    nuke.Account,
		Resource: &CodeConnectionsRepositoryLink{},
		Lister:   &CodeConnectionsRepositoryLinkLister{},
		// A repository link cannot be deleted while sync configurations still use it.
		DependsOn: []string{
			CodeConnectionsSyncConfigurationResource,
		},
	})
}

type CodeConnectionsRepositoryLinkLister struct {
	mockSvc CodeConnectionsRepositoryLinkClient
}

func (l *CodeConnectionsRepositoryLinkLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc CodeConnectionsRepositoryLinkClient
	if l.mockSvc != nil {
		svc = l.mockSvc
	} else {
		svc = codeconnections.NewFromConfig(*opts.Config)
	}

	var resources []resource.Resource

	paginator := codeconnections.NewListRepositoryLinksPaginator(svc, &codeconnections.ListRepositoryLinksInput{})

	for paginator.HasMorePages() {
		resp, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for i := range resp.RepositoryLinks {
			link := &resp.RepositoryLinks[i]
			resources = append(resources, &CodeConnectionsRepositoryLink{
				svc:            svc,
				ID:             link.RepositoryLinkId,
				ARN:            link.RepositoryLinkArn,
				ConnectionArn:  link.ConnectionArn,
				OwnerID:        link.OwnerId,
				RepositoryName: link.RepositoryName,
				ProviderType:   string(link.ProviderType),
			})
		}
	}

	return resources, nil
}

type CodeConnectionsRepositoryLink struct {
	svc            CodeConnectionsRepositoryLinkClient
	ID             *string
	ARN            *string
	ConnectionArn  *string
	OwnerID        *string
	RepositoryName *string
	ProviderType   string
}

func (r *CodeConnectionsRepositoryLink) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteRepositoryLink(ctx, &codeconnections.DeleteRepositoryLinkInput{
		RepositoryLinkId: r.ID,
	})
	return err
}

func (r *CodeConnectionsRepositoryLink) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *CodeConnectionsRepositoryLink) String() string {
	if r.OwnerID != nil && r.RepositoryName != nil {
		return *r.OwnerID + "/" + *r.RepositoryName
	}
	return *r.ID
}
