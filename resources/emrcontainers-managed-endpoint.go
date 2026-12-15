package resources

import (
	"context"
	"fmt"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/emrcontainers"
	emrcontainerstypes "github.com/aws/aws-sdk-go-v2/service/emrcontainers/types"

	"github.com/ekristen/libnuke/pkg/registry"
	"github.com/ekristen/libnuke/pkg/resource"
	"github.com/ekristen/libnuke/pkg/types"

	"github.com/ekristen/aws-nuke/v3/pkg/nuke"
)

const EMRContainersManagedEndpointResource = "EMRContainersManagedEndpoint"

// EMRContainersManagedEndpointClient is the interface for the emrcontainers operations used by the EMR on EKS
// managed endpoint lister and resource. It exists so the List and Remove paths can be exercised with a mock.
type EMRContainersManagedEndpointClient interface {
	ListVirtualClusters(ctx context.Context, params *emrcontainers.ListVirtualClustersInput,
		optFns ...func(*emrcontainers.Options)) (*emrcontainers.ListVirtualClustersOutput, error)
	ListManagedEndpoints(ctx context.Context, params *emrcontainers.ListManagedEndpointsInput,
		optFns ...func(*emrcontainers.Options)) (*emrcontainers.ListManagedEndpointsOutput, error)
	DeleteManagedEndpoint(ctx context.Context, params *emrcontainers.DeleteManagedEndpointInput,
		optFns ...func(*emrcontainers.Options)) (*emrcontainers.DeleteManagedEndpointOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     EMRContainersManagedEndpointResource,
		Scope:    nuke.Account,
		Resource: &EMRContainersManagedEndpoint{},
		Lister:   &EMRContainersManagedEndpointLister{},
	})
}

type EMRContainersManagedEndpointLister struct {
	mockSvc EMRContainersManagedEndpointClient
}

func (l *EMRContainersManagedEndpointLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc EMRContainersManagedEndpointClient
	if l.mockSvc != nil {
		svc = l.mockSvc
	} else {
		svc = emrcontainers.NewFromConfig(*opts.Config)
	}

	var resources []resource.Resource

	var parents []string

	parentParams := &emrcontainers.ListVirtualClustersInput{}
	parentPaginator := emrcontainers.NewListVirtualClustersPaginator(svc, parentParams)
	for parentPaginator.HasMorePages() {
		parentPage, err := parentPaginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}
		for i := range parentPage.VirtualClusters {
			p := &parentPage.VirtualClusters[i]
			if p.State == emrcontainerstypes.VirtualClusterStateTerminated ||
				p.State == emrcontainerstypes.VirtualClusterStateTerminatedWithErrors {
				continue
			}
			parents = append(parents, aws.ToString(p.Id))
		}
	}

	for _, parent := range parents {
		params := &emrcontainers.ListManagedEndpointsInput{
			VirtualClusterId: aws.String(parent),
		}
		paginator := emrcontainers.NewListManagedEndpointsPaginator(svc, params)

		for paginator.HasMorePages() {
			resp, err := paginator.NextPage(ctx)
			if err != nil {
				return nil, err
			}

			for i := range resp.Endpoints {
				item := &resp.Endpoints[i]
				resources = append(resources, &EMRContainersManagedEndpoint{
					svc:              svc,
					ID:               item.Id,
					ARN:              item.Arn,
					Name:             item.Name,
					VirtualClusterID: item.VirtualClusterId,
					Type:             item.Type,
					State:            string(item.State),
					CreatedAt:        item.CreatedAt,
					Tags:             item.Tags,
				})
			}
		}
	}

	return resources, nil
}

// EMRContainersManagedEndpoint represents an EMR on EKS managed endpoint.
type EMRContainersManagedEndpoint struct {
	svc              EMRContainersManagedEndpointClient
	ID               *string
	ARN              *string
	Name             *string
	VirtualClusterID *string
	Type             *string
	State            string
	CreatedAt        *time.Time
	Tags             map[string]string
}

func (r *EMRContainersManagedEndpoint) Filter() error {
	if r.State == string(emrcontainerstypes.EndpointStateTerminated) ||
		r.State == string(emrcontainerstypes.EndpointStateTerminatedWithErrors) {
		return fmt.Errorf("managed endpoint already terminated")
	}
	return nil
}

func (r *EMRContainersManagedEndpoint) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteManagedEndpoint(ctx, &emrcontainers.DeleteManagedEndpointInput{
		Id:               r.ID,
		VirtualClusterId: r.VirtualClusterID,
	})
	return err
}

func (r *EMRContainersManagedEndpoint) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *EMRContainersManagedEndpoint) String() string {
	return aws.ToString(r.Name)
}
