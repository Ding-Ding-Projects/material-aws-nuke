package resources

import (
	"context"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/deadline"

	"github.com/ekristen/libnuke/pkg/registry"
	"github.com/ekristen/libnuke/pkg/resource"
	"github.com/ekristen/libnuke/pkg/types"

	"github.com/ekristen/aws-nuke/v3/pkg/nuke"
)

const DeadlineMonitorResource = "DeadlineMonitor"

// DeadlineMonitorClient is the interface for the deadline operations used by the Deadline Cloud monitor lister
// and resource. It exists so the List and Remove paths can be exercised with a mock.
type DeadlineMonitorClient interface {
	ListMonitors(ctx context.Context, params *deadline.ListMonitorsInput,
		optFns ...func(*deadline.Options)) (*deadline.ListMonitorsOutput, error)
	DeleteMonitor(ctx context.Context, params *deadline.DeleteMonitorInput,
		optFns ...func(*deadline.Options)) (*deadline.DeleteMonitorOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     DeadlineMonitorResource,
		Scope:    nuke.Account,
		Resource: &DeadlineMonitor{},
		Lister:   &DeadlineMonitorLister{},
	})
}

type DeadlineMonitorLister struct {
	mockSvc DeadlineMonitorClient
}

func (l *DeadlineMonitorLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc DeadlineMonitorClient
	if l.mockSvc != nil {
		svc = l.mockSvc
	} else {
		svc = deadline.NewFromConfig(*opts.Config)
	}

	var resources []resource.Resource

	params := &deadline.ListMonitorsInput{}
	paginator := deadline.NewListMonitorsPaginator(svc, params)

	for paginator.HasMorePages() {
		resp, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for i := range resp.Monitors {
			item := &resp.Monitors[i]
			resources = append(resources, &DeadlineMonitor{
				svc:       svc,
				ID:        item.MonitorId,
				Name:      item.DisplayName,
				Subdomain: item.Subdomain,
				CreatedAt: item.CreatedAt,
			})
		}
	}

	return resources, nil
}

// DeadlineMonitor represents a Deadline Cloud monitor.
type DeadlineMonitor struct {
	svc       DeadlineMonitorClient
	ID        *string
	Name      *string
	Subdomain *string
	CreatedAt *time.Time
}

func (r *DeadlineMonitor) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteMonitor(ctx, &deadline.DeleteMonitorInput{
		MonitorId: r.ID,
	})
	return err
}

func (r *DeadlineMonitor) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *DeadlineMonitor) String() string {
	return aws.ToString(r.Name)
}
