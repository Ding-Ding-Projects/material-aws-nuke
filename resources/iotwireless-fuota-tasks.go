package resources

import (
	"context"

	"github.com/aws/aws-sdk-go-v2/service/iotwireless"

	"github.com/ekristen/libnuke/pkg/registry"
	"github.com/ekristen/libnuke/pkg/resource"
	"github.com/ekristen/libnuke/pkg/types"

	"github.com/ekristen/aws-nuke/v3/pkg/nuke"
)

const IoTWirelessFuotaTaskResource = "IoTWirelessFuotaTask"

// IoTWirelessFuotaTaskClient is the interface for the iotwireless operations used by the
// IoTWirelessFuotaTask lister and resource. It exists so the List and Remove paths can be
// exercised with a mock.
type IoTWirelessFuotaTaskClient interface {
	ListFuotaTasks(ctx context.Context, params *iotwireless.ListFuotaTasksInput,
		optFns ...func(*iotwireless.Options)) (*iotwireless.ListFuotaTasksOutput, error)
	DeleteFuotaTask(ctx context.Context, params *iotwireless.DeleteFuotaTaskInput,
		optFns ...func(*iotwireless.Options)) (*iotwireless.DeleteFuotaTaskOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     IoTWirelessFuotaTaskResource,
		Scope:    nuke.Account,
		Resource: &IoTWirelessFuotaTask{},
		Lister:   &IoTWirelessFuotaTaskLister{},
	})
}

type IoTWirelessFuotaTaskLister struct {
	mockSvc IoTWirelessFuotaTaskClient
}

func (l *IoTWirelessFuotaTaskLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc IoTWirelessFuotaTaskClient
	if l.mockSvc != nil {
		svc = l.mockSvc
	} else {
		svc = iotwireless.NewFromConfig(*opts.Config)
	}

	var resources []resource.Resource

	params := &iotwireless.ListFuotaTasksInput{}

	paginator := iotwireless.NewListFuotaTasksPaginator(svc, params)

	for paginator.HasMorePages() {
		resp, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for i := range resp.FuotaTaskList {
			item := &resp.FuotaTaskList[i]
			resources = append(resources, &IoTWirelessFuotaTask{
				svc:  svc,
				ID:   item.Id,
				Name: item.Name,
				ARN:  item.Arn,
			})
		}
	}

	return resources, nil
}

type IoTWirelessFuotaTask struct {
	svc  IoTWirelessFuotaTaskClient
	ID   *string
	Name *string
	ARN  *string
}

func (r *IoTWirelessFuotaTask) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteFuotaTask(ctx, &iotwireless.DeleteFuotaTaskInput{
		Id: r.ID,
	})
	return err
}

func (r *IoTWirelessFuotaTask) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *IoTWirelessFuotaTask) String() string {
	if r.Name != nil {
		return *r.Name
	}
	return *r.ID
}
