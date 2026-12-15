package resources

import (
	"context"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/emrcontainers"

	"github.com/ekristen/libnuke/pkg/registry"
	"github.com/ekristen/libnuke/pkg/resource"
	"github.com/ekristen/libnuke/pkg/types"

	"github.com/ekristen/aws-nuke/v3/pkg/nuke"
)

const EMRContainersSecurityConfigurationResource = "EMRContainersSecurityConfiguration"

// EMRContainersSecurityConfigurationClient is the interface for the emrcontainers operations used by the EMR on
// EKS security configuration lister and resource. It exists so the List and Remove paths can be exercised with a
// mock.
type EMRContainersSecurityConfigurationClient interface {
	ListSecurityConfigurations(ctx context.Context, params *emrcontainers.ListSecurityConfigurationsInput,
		optFns ...func(*emrcontainers.Options)) (*emrcontainers.ListSecurityConfigurationsOutput, error)
	DeleteSecurityConfiguration(ctx context.Context, params *emrcontainers.DeleteSecurityConfigurationInput,
		optFns ...func(*emrcontainers.Options)) (*emrcontainers.DeleteSecurityConfigurationOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     EMRContainersSecurityConfigurationResource,
		Scope:    nuke.Account,
		Resource: &EMRContainersSecurityConfiguration{},
		Lister:   &EMRContainersSecurityConfigurationLister{},
		DependsOn: []string{
			EMRContainersVirtualClusterResource,
		},
	})
}

type EMRContainersSecurityConfigurationLister struct {
	mockSvc EMRContainersSecurityConfigurationClient
}

func (l *EMRContainersSecurityConfigurationLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc EMRContainersSecurityConfigurationClient
	if l.mockSvc != nil {
		svc = l.mockSvc
	} else {
		svc = emrcontainers.NewFromConfig(*opts.Config)
	}

	var resources []resource.Resource

	params := &emrcontainers.ListSecurityConfigurationsInput{}
	paginator := emrcontainers.NewListSecurityConfigurationsPaginator(svc, params)

	for paginator.HasMorePages() {
		resp, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for i := range resp.SecurityConfigurations {
			item := &resp.SecurityConfigurations[i]
			resources = append(resources, &EMRContainersSecurityConfiguration{
				svc:       svc,
				ID:        item.Id,
				ARN:       item.Arn,
				Name:      item.Name,
				CreatedAt: item.CreatedAt,
				Tags:      item.Tags,
			})
		}
	}

	return resources, nil
}

// EMRContainersSecurityConfiguration represents an EMR on EKS security configuration.
type EMRContainersSecurityConfiguration struct {
	svc       EMRContainersSecurityConfigurationClient
	ID        *string
	ARN       *string
	Name      *string
	CreatedAt *time.Time
	Tags      map[string]string
}

func (r *EMRContainersSecurityConfiguration) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteSecurityConfiguration(ctx, &emrcontainers.DeleteSecurityConfigurationInput{
		Id: r.ID,
	})
	return err
}

func (r *EMRContainersSecurityConfiguration) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *EMRContainersSecurityConfiguration) String() string {
	return aws.ToString(r.Name)
}
