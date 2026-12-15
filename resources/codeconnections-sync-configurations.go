package resources

import (
	"context"

	"github.com/aws/aws-sdk-go-v2/service/codeconnections"
	codeconnectionstypes "github.com/aws/aws-sdk-go-v2/service/codeconnections/types"

	"github.com/ekristen/libnuke/pkg/registry"
	"github.com/ekristen/libnuke/pkg/resource"
	"github.com/ekristen/libnuke/pkg/types"

	"github.com/ekristen/aws-nuke/v3/pkg/nuke"
)

const CodeConnectionsSyncConfigurationResource = "CodeConnectionsSyncConfiguration"

// CodeConnectionsSyncConfigurationClient is the subset of the CodeConnections API used by the
// sync configuration lister and resource, so both can be exercised with a mock.
type CodeConnectionsSyncConfigurationClient interface {
	ListRepositoryLinks(ctx context.Context, params *codeconnections.ListRepositoryLinksInput,
		optFns ...func(*codeconnections.Options)) (*codeconnections.ListRepositoryLinksOutput, error)
	ListSyncConfigurations(ctx context.Context, params *codeconnections.ListSyncConfigurationsInput,
		optFns ...func(*codeconnections.Options)) (*codeconnections.ListSyncConfigurationsOutput, error)
	DeleteSyncConfiguration(ctx context.Context, params *codeconnections.DeleteSyncConfigurationInput,
		optFns ...func(*codeconnections.Options)) (*codeconnections.DeleteSyncConfigurationOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     CodeConnectionsSyncConfigurationResource,
		Scope:    nuke.Account,
		Resource: &CodeConnectionsSyncConfiguration{},
		Lister:   &CodeConnectionsSyncConfigurationLister{},
	})
}

// CodeConnectionsSyncConfigurationLister lists Git sync configurations. Sync configurations can only
// be listed per repository link, so every repository link is walked. Deleting a sync configuration
// stops syncing; it does not delete the resource (for example a CloudFormation stack) it kept in sync.
type CodeConnectionsSyncConfigurationLister struct {
	mockSvc CodeConnectionsSyncConfigurationClient
}

func (l *CodeConnectionsSyncConfigurationLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc CodeConnectionsSyncConfigurationClient
	if l.mockSvc != nil {
		svc = l.mockSvc
	} else {
		svc = codeconnections.NewFromConfig(*opts.Config)
	}

	var resources []resource.Resource

	links := codeconnections.NewListRepositoryLinksPaginator(svc, &codeconnections.ListRepositoryLinksInput{})

	for links.HasMorePages() {
		resp, err := links.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for i := range resp.RepositoryLinks {
			found, err := l.listForLink(ctx, svc, resp.RepositoryLinks[i].RepositoryLinkId)
			if err != nil {
				return nil, err
			}
			resources = append(resources, found...)
		}
	}

	return resources, nil
}

func (l *CodeConnectionsSyncConfigurationLister) listForLink(ctx context.Context,
	svc CodeConnectionsSyncConfigurationClient, linkID *string) ([]resource.Resource, error) {
	var resources []resource.Resource

	paginator := codeconnections.NewListSyncConfigurationsPaginator(svc, &codeconnections.ListSyncConfigurationsInput{
		RepositoryLinkId: linkID,
		SyncType:         codeconnectionstypes.SyncConfigurationTypeCfnStackSync,
	})

	for paginator.HasMorePages() {
		resp, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for i := range resp.SyncConfigurations {
			cfg := &resp.SyncConfigurations[i]
			resources = append(resources, &CodeConnectionsSyncConfiguration{
				svc:              svc,
				ResourceName:     cfg.ResourceName,
				SyncType:         string(cfg.SyncType),
				RepositoryLinkID: cfg.RepositoryLinkId,
				RepositoryName:   cfg.RepositoryName,
				Branch:           cfg.Branch,
				RoleArn:          cfg.RoleArn,
			})
		}
	}

	return resources, nil
}

type CodeConnectionsSyncConfiguration struct {
	svc              CodeConnectionsSyncConfigurationClient
	ResourceName     *string
	SyncType         string
	RepositoryLinkID *string
	RepositoryName   *string
	Branch           *string
	RoleArn          *string
}

func (r *CodeConnectionsSyncConfiguration) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteSyncConfiguration(ctx, &codeconnections.DeleteSyncConfigurationInput{
		ResourceName: r.ResourceName,
		SyncType:     codeconnectionstypes.SyncConfigurationType(r.SyncType),
	})
	return err
}

func (r *CodeConnectionsSyncConfiguration) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *CodeConnectionsSyncConfiguration) String() string {
	return *r.ResourceName
}
