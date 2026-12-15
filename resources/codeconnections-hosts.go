package resources

import (
	"context"
	"fmt"

	"github.com/aws/aws-sdk-go-v2/service/codeconnections"

	"github.com/ekristen/libnuke/pkg/registry"
	"github.com/ekristen/libnuke/pkg/resource"
	"github.com/ekristen/libnuke/pkg/types"

	"github.com/ekristen/aws-nuke/v3/pkg/nuke"
)

const CodeConnectionsHostResource = "CodeConnectionsHost"

// codeConnectionsHostDeletingStatus is reported while a host and its VPC configuration are being removed.
const codeConnectionsHostDeletingStatus = "VPC_CONFIG_DELETING"

// CodeConnectionsHostClient is the subset of the CodeConnections API used by the host lister and
// resource, so both can be exercised with a mock.
type CodeConnectionsHostClient interface {
	ListHosts(ctx context.Context, params *codeconnections.ListHostsInput,
		optFns ...func(*codeconnections.Options)) (*codeconnections.ListHostsOutput, error)
	DeleteHost(ctx context.Context, params *codeconnections.DeleteHostInput,
		optFns ...func(*codeconnections.Options)) (*codeconnections.DeleteHostOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     CodeConnectionsHostResource,
		Scope:    nuke.Account,
		Resource: &CodeConnectionsHost{},
		Lister:   &CodeConnectionsHostLister{},
		// A host cannot be deleted while connections still use it. Connections are handled by the
		// existing CodeStarConnection resource, which lists the same connections.
		DependsOn: []string{
			CodeStarConnectionResource,
		},
	})
}

type CodeConnectionsHostLister struct {
	mockSvc CodeConnectionsHostClient
}

func (l *CodeConnectionsHostLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc CodeConnectionsHostClient
	if l.mockSvc != nil {
		svc = l.mockSvc
	} else {
		svc = codeconnections.NewFromConfig(*opts.Config)
	}

	var resources []resource.Resource

	paginator := codeconnections.NewListHostsPaginator(svc, &codeconnections.ListHostsInput{})

	for paginator.HasMorePages() {
		resp, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for i := range resp.Hosts {
			host := &resp.Hosts[i]
			resources = append(resources, &CodeConnectionsHost{
				svc:              svc,
				ARN:              host.HostArn,
				Name:             host.Name,
				ProviderType:     string(host.ProviderType),
				ProviderEndpoint: host.ProviderEndpoint,
				Status:           host.Status,
			})
		}
	}

	return resources, nil
}

type CodeConnectionsHost struct {
	svc              CodeConnectionsHostClient
	ARN              *string
	Name             *string
	ProviderType     string
	ProviderEndpoint *string
	Status           *string
}

func (r *CodeConnectionsHost) Filter() error {
	if r.Status != nil && *r.Status == codeConnectionsHostDeletingStatus {
		return fmt.Errorf("already deleting")
	}
	return nil
}

func (r *CodeConnectionsHost) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteHost(ctx, &codeconnections.DeleteHostInput{
		HostArn: r.ARN,
	})
	return err
}

func (r *CodeConnectionsHost) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *CodeConnectionsHost) String() string {
	return *r.Name
}
