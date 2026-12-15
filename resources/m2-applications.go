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

const M2ApplicationResource = "M2Application"

// M2ApplicationClient is the interface for the m2 operations used by the
// M2Application lister and resource. It exists so the List and Remove paths can be
// exercised with a mock.
type M2ApplicationClient interface {
	ListApplications(ctx context.Context, params *m2.ListApplicationsInput,
		optFns ...func(*m2.Options)) (*m2.ListApplicationsOutput, error)
	StopApplication(ctx context.Context, params *m2.StopApplicationInput,
		optFns ...func(*m2.Options)) (*m2.StopApplicationOutput, error)
	DeleteApplicationFromEnvironment(ctx context.Context, params *m2.DeleteApplicationFromEnvironmentInput,
		optFns ...func(*m2.Options)) (*m2.DeleteApplicationFromEnvironmentOutput, error)
	DeleteApplication(ctx context.Context, params *m2.DeleteApplicationInput,
		optFns ...func(*m2.Options)) (*m2.DeleteApplicationOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     M2ApplicationResource,
		Scope:    nuke.Account,
		Resource: &M2Application{},
		Lister:   &M2ApplicationLister{},
	})
}

type M2ApplicationLister struct {
	mockSvc M2ApplicationClient
}

func (l *M2ApplicationLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc M2ApplicationClient
	if l.mockSvc != nil {
		svc = l.mockSvc
	} else {
		svc = m2.NewFromConfig(*opts.Config)
	}

	var resources []resource.Resource

	params := &m2.ListApplicationsInput{}

	paginator := m2.NewListApplicationsPaginator(svc, params)

	for paginator.HasMorePages() {
		resp, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for i := range resp.Applications {
			item := &resp.Applications[i]
			resources = append(resources, &M2Application{
				svc:           svc,
				ID:            item.ApplicationId,
				Name:          item.Name,
				ARN:           item.ApplicationArn,
				Status:        string(item.Status),
				EnvironmentID: item.EnvironmentId,
				EngineType:    string(item.EngineType),
				CreatedAt:     item.CreationTime,
			})
		}
	}

	return resources, nil
}

type M2Application struct {
	svc           M2ApplicationClient
	detached      bool
	ID            *string
	Name          *string
	ARN           *string
	Status        string
	EnvironmentID *string
	EngineType    string
	CreatedAt     *time.Time
}

func (r *M2Application) Filter() error {
	if r.Status == string(m2types.ApplicationLifecycleDeleting) || r.Status == string(m2types.ApplicationLifecycleDeletingFromEnvironment) {
		return fmt.Errorf("already being deleted")
	}
	return nil
}

func (r *M2Application) Remove(ctx context.Context) error {
	// A running application must be stopped before it can be removed. Stopping is asynchronous, so
	// the following calls may fail on the first attempt and succeed on a later retry.
	if r.Status == string(m2types.ApplicationLifecycleRunning) {
		if _, err := r.svc.StopApplication(ctx, &m2.StopApplicationInput{
			ApplicationId: r.ID,
			ForceStop:     true,
		}); err != nil {
			return err
		}
		r.Status = string(m2types.ApplicationLifecycleStopping)
	}

	// An application that was deployed to a runtime environment is removed from it first, so that
	// the environment itself can be deleted afterwards.
	if r.EnvironmentID != nil && !r.detached {
		if _, err := r.svc.DeleteApplicationFromEnvironment(ctx, &m2.DeleteApplicationFromEnvironmentInput{
			ApplicationId: r.ID,
			EnvironmentId: r.EnvironmentID,
		}); err != nil {
			return err
		}
		r.detached = true
	}

	_, err := r.svc.DeleteApplication(ctx, &m2.DeleteApplicationInput{
		ApplicationId: r.ID,
	})
	return err
}

func (r *M2Application) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *M2Application) String() string {
	if r.Name != nil {
		return *r.Name
	}
	return *r.ID
}
