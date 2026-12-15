package resources

import (
	"context"

	"github.com/aws/aws-sdk-go-v2/service/internetmonitor"
	internetmonitortypes "github.com/aws/aws-sdk-go-v2/service/internetmonitor/types"

	"github.com/ekristen/libnuke/pkg/registry"
	"github.com/ekristen/libnuke/pkg/resource"
	"github.com/ekristen/libnuke/pkg/types"

	"github.com/ekristen/aws-nuke/v3/pkg/nuke"
)

const InternetMonitorMonitorResource = "InternetMonitorMonitor"

// InternetMonitorMonitorClient is the interface for the internetmonitor operations used by the
// InternetMonitorMonitor lister and resource. It exists so the List and Remove paths can be
// exercised with a mock.
type InternetMonitorMonitorClient interface {
	ListMonitors(ctx context.Context, params *internetmonitor.ListMonitorsInput,
		optFns ...func(*internetmonitor.Options)) (*internetmonitor.ListMonitorsOutput, error)
	UpdateMonitor(ctx context.Context, params *internetmonitor.UpdateMonitorInput,
		optFns ...func(*internetmonitor.Options)) (*internetmonitor.UpdateMonitorOutput, error)
	DeleteMonitor(ctx context.Context, params *internetmonitor.DeleteMonitorInput,
		optFns ...func(*internetmonitor.Options)) (*internetmonitor.DeleteMonitorOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     InternetMonitorMonitorResource,
		Scope:    nuke.Account,
		Resource: &InternetMonitorMonitor{},
		Lister:   &InternetMonitorMonitorLister{},
	})
}

type InternetMonitorMonitorLister struct {
	mockSvc InternetMonitorMonitorClient
}

func (l *InternetMonitorMonitorLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc InternetMonitorMonitorClient
	if l.mockSvc != nil {
		svc = l.mockSvc
	} else {
		svc = internetmonitor.NewFromConfig(*opts.Config)
	}

	var resources []resource.Resource

	params := &internetmonitor.ListMonitorsInput{}

	paginator := internetmonitor.NewListMonitorsPaginator(svc, params)

	for paginator.HasMorePages() {
		resp, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for i := range resp.Monitors {
			item := &resp.Monitors[i]
			resources = append(resources, &InternetMonitorMonitor{
				svc:              svc,
				Name:             item.MonitorName,
				ARN:              item.MonitorArn,
				Status:           string(item.Status),
				ProcessingStatus: string(item.ProcessingStatus),
			})
		}
	}

	return resources, nil
}

type InternetMonitorMonitor struct {
	svc              InternetMonitorMonitorClient
	Name             *string
	ARN              *string
	Status           string
	ProcessingStatus string
}

func (r *InternetMonitorMonitor) Remove(ctx context.Context) error {
	// A monitor must be set to INACTIVE before it can be deleted.
	if r.Status != string(internetmonitortypes.MonitorConfigStateInactive) {
		if _, err := r.svc.UpdateMonitor(ctx, &internetmonitor.UpdateMonitorInput{
			MonitorName: r.Name,
			Status:      internetmonitortypes.MonitorConfigStateInactive,
		}); err != nil {
			return err
		}
		r.Status = string(internetmonitortypes.MonitorConfigStateInactive)
	}

	_, err := r.svc.DeleteMonitor(ctx, &internetmonitor.DeleteMonitorInput{
		MonitorName: r.Name,
	})
	return err
}

func (r *InternetMonitorMonitor) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *InternetMonitorMonitor) String() string {
	return *r.Name
}
