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

const EMRContainersVirtualClusterResource = "EMRContainersVirtualCluster"

// EMRContainersVirtualClusterClient is the interface for the emrcontainers operations used by the EMR on EKS
// virtual cluster lister and resource. It exists so the List and Remove paths can be exercised with a mock.
type EMRContainersVirtualClusterClient interface {
	ListVirtualClusters(ctx context.Context, params *emrcontainers.ListVirtualClustersInput,
		optFns ...func(*emrcontainers.Options)) (*emrcontainers.ListVirtualClustersOutput, error)
	DeleteVirtualCluster(ctx context.Context, params *emrcontainers.DeleteVirtualClusterInput,
		optFns ...func(*emrcontainers.Options)) (*emrcontainers.DeleteVirtualClusterOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     EMRContainersVirtualClusterResource,
		Scope:    nuke.Account,
		Resource: &EMRContainersVirtualCluster{},
		Lister:   &EMRContainersVirtualClusterLister{},
		DependsOn: []string{
			EMRContainersManagedEndpointResource,
		},
	})
}

type EMRContainersVirtualClusterLister struct {
	mockSvc EMRContainersVirtualClusterClient
}

func (l *EMRContainersVirtualClusterLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc EMRContainersVirtualClusterClient
	if l.mockSvc != nil {
		svc = l.mockSvc
	} else {
		svc = emrcontainers.NewFromConfig(*opts.Config)
	}

	var resources []resource.Resource

	params := &emrcontainers.ListVirtualClustersInput{}
	paginator := emrcontainers.NewListVirtualClustersPaginator(svc, params)

	for paginator.HasMorePages() {
		resp, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for i := range resp.VirtualClusters {
			item := &resp.VirtualClusters[i]
			resources = append(resources, &EMRContainersVirtualCluster{
				svc:       svc,
				ID:        item.Id,
				ARN:       item.Arn,
				Name:      item.Name,
				State:     string(item.State),
				CreatedAt: item.CreatedAt,
				Tags:      item.Tags,
			})
		}
	}

	return resources, nil
}

// EMRContainersVirtualCluster represents an EMR on EKS virtual cluster.
type EMRContainersVirtualCluster struct {
	svc       EMRContainersVirtualClusterClient
	ID        *string
	ARN       *string
	Name      *string
	State     string
	CreatedAt *time.Time
	Tags      map[string]string
}

func (r *EMRContainersVirtualCluster) Filter() error {
	if r.State == string(emrcontainerstypes.VirtualClusterStateTerminated) ||
		r.State == string(emrcontainerstypes.VirtualClusterStateTerminatedWithErrors) {
		return fmt.Errorf("virtual cluster already terminated")
	}
	return nil
}

func (r *EMRContainersVirtualCluster) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteVirtualCluster(ctx, &emrcontainers.DeleteVirtualClusterInput{
		Id: r.ID,
	})
	return err
}

func (r *EMRContainersVirtualCluster) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *EMRContainersVirtualCluster) String() string {
	return aws.ToString(r.Name)
}
