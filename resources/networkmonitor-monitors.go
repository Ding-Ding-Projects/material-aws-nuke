package resources

import (
	"context"
	"fmt"

	"github.com/gotidy/ptr"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/networkmonitor"
	networkmonitortypes "github.com/aws/aws-sdk-go-v2/service/networkmonitor/types"

	"github.com/ekristen/libnuke/pkg/registry"
	"github.com/ekristen/libnuke/pkg/resource"
	"github.com/ekristen/libnuke/pkg/types"

	"github.com/ekristen/aws-nuke/v3/pkg/nuke"
)

const NetworkMonitorMonitorResource = "NetworkMonitorMonitor"

// NetworkMonitorMonitorClient is the interface for the networkmonitor operations
// that the NetworkMonitorMonitor lister and resource use. It exists so the List and Remove paths
// can be exercised with a mock.
type NetworkMonitorMonitorClient interface {
	ListMonitors(ctx context.Context,
		params *networkmonitor.ListMonitorsInput, optFns ...func(*networkmonitor.Options),
	) (*networkmonitor.ListMonitorsOutput, error)
	DeleteMonitor(ctx context.Context,
		params *networkmonitor.DeleteMonitorInput, optFns ...func(*networkmonitor.Options),
	) (*networkmonitor.DeleteMonitorOutput, error)
	GetMonitor(ctx context.Context,
		params *networkmonitor.GetMonitorInput, optFns ...func(*networkmonitor.Options),
	) (*networkmonitor.GetMonitorOutput, error)
	DeleteProbe(ctx context.Context,
		params *networkmonitor.DeleteProbeInput, optFns ...func(*networkmonitor.Options),
	) (*networkmonitor.DeleteProbeOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     NetworkMonitorMonitorResource,
		Scope:    nuke.Account,
		Resource: &NetworkMonitorMonitor{},
		Lister:   &NetworkMonitorMonitorLister{},
	})
}

type NetworkMonitorMonitorLister struct {
	mockSvc NetworkMonitorMonitorClient
}

func (l *NetworkMonitorMonitorLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc NetworkMonitorMonitorClient
	if l.mockSvc != nil {
		svc = l.mockSvc
	} else {
		svc = networkmonitor.NewFromConfig(*opts.Config)
	}

	var resources []resource.Resource

	paginator := networkmonitor.NewListMonitorsPaginator(svc, &networkmonitor.ListMonitorsInput{
		MaxResults: aws.Int32(100),
	})

	for paginator.HasMorePages() {
		resp, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for i := range resp.Monitors {
			item := &resp.Monitors[i]
			newResource := &NetworkMonitorMonitor{
				svc:   svc,
				Name:  item.MonitorName,
				ARN:   item.MonitorArn,
				State: string(item.State),
				Tags:  item.Tags,
			}

			resources = append(resources, newResource)
		}
	}

	return resources, nil
}

type NetworkMonitorMonitor struct {
	svc   NetworkMonitorMonitorClient
	Name  *string
	ARN   *string
	State string
	Tags  map[string]string
}

func (r *NetworkMonitorMonitor) Filter() error {
	if r.State == string(networkmonitortypes.MonitorStateDeleting) {
		return fmt.Errorf("monitor is already being deleted")
	}

	return nil
}

func (r *NetworkMonitorMonitor) Remove(ctx context.Context) error {
	// Remove the monitor's probes first. Probes are billed individually and are deleted
	// asynchronously, so DeleteMonitor may fail until they are gone and aws-nuke retries it.
	monitor, err := r.svc.GetMonitor(ctx, &networkmonitor.GetMonitorInput{
		MonitorName: r.Name,
	})
	if err != nil {
		return err
	}

	for i := range monitor.Probes {
		probe := &monitor.Probes[i]
		if probe.State == networkmonitortypes.ProbeStateDeleting || probe.State == networkmonitortypes.ProbeStateDeleted {
			continue
		}

		if _, err := r.svc.DeleteProbe(ctx, &networkmonitor.DeleteProbeInput{
			MonitorName: r.Name,
			ProbeId:     probe.ProbeId,
		}); err != nil {
			return err
		}
	}

	_, err = r.svc.DeleteMonitor(ctx, &networkmonitor.DeleteMonitorInput{
		MonitorName: r.Name,
	})
	return err
}

func (r *NetworkMonitorMonitor) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *NetworkMonitorMonitor) String() string {
	return ptr.ToString(r.Name)
}
