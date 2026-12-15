package resources

import (
	"context"
	"fmt"
	"time"

	"github.com/aws/aws-sdk-go-v2/service/m2"
	m2types "github.com/aws/aws-sdk-go-v2/service/m2/types"

	"github.com/ekristen/libnuke/pkg/registry"
	"github.com/ekristen/libnuke/pkg/resource"
	"github.com/ekristen/libnuke/pkg/types"

	"github.com/ekristen/aws-nuke/v3/pkg/nuke"
)

const M2EnvironmentResource = "M2Environment"

// M2EnvironmentClient is the interface for the m2 operations used by the
// M2Environment lister and resource. It exists so the List and Remove paths can be
// exercised with a mock.
type M2EnvironmentClient interface {
	ListEnvironments(ctx context.Context, params *m2.ListEnvironmentsInput,
		optFns ...func(*m2.Options)) (*m2.ListEnvironmentsOutput, error)
	DeleteEnvironment(ctx context.Context, params *m2.DeleteEnvironmentInput,
		optFns ...func(*m2.Options)) (*m2.DeleteEnvironmentOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     M2EnvironmentResource,
		Scope:    nuke.Account,
		Resource: &M2Environment{},
		Lister:   &M2EnvironmentLister{},
		DependsOn: []string{
			M2ApplicationResource,
		},
	})
}

type M2EnvironmentLister struct {
	mockSvc M2EnvironmentClient
}

func (l *M2EnvironmentLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc M2EnvironmentClient
	if l.mockSvc != nil {
		svc = l.mockSvc
	} else {
		svc = m2.NewFromConfig(*opts.Config)
	}

	var resources []resource.Resource

	params := &m2.ListEnvironmentsInput{}

	paginator := m2.NewListEnvironmentsPaginator(svc, params)

	for paginator.HasMorePages() {
		resp, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for i := range resp.Environments {
			item := &resp.Environments[i]
			resources = append(resources, &M2Environment{
				svc:           svc,
				ID:            item.EnvironmentId,
				Name:          item.Name,
				ARN:           item.EnvironmentArn,
				Status:        string(item.Status),
				EngineType:    string(item.EngineType),
				EngineVersion: item.EngineVersion,
				InstanceType:  item.InstanceType,
				CreatedAt:     item.CreationTime,
			})
		}
	}

	return resources, nil
}

type M2Environment struct {
	svc           M2EnvironmentClient
	ID            *string
	Name          *string
	ARN           *string
	Status        string
	EngineType    string
	EngineVersion *string
	InstanceType  *string
	CreatedAt     *time.Time
}

func (r *M2Environment) Filter() error {
	if r.Status == string(m2types.EnvironmentLifecycleDeleting) {
		return fmt.Errorf("already being deleted")
	}
	return nil
}

func (r *M2Environment) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteEnvironment(ctx, &m2.DeleteEnvironmentInput{
		EnvironmentId: r.ID,
	})
	return err
}

func (r *M2Environment) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *M2Environment) String() string {
	if r.Name != nil {
		return *r.Name
	}
	return *r.ID
}
