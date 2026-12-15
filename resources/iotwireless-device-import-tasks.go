package resources

import (
	"context"
	"fmt"
	"time"

	"github.com/aws/aws-sdk-go-v2/service/iotwireless"
	iotwirelesstypes "github.com/aws/aws-sdk-go-v2/service/iotwireless/types"

	"github.com/ekristen/libnuke/pkg/registry"
	"github.com/ekristen/libnuke/pkg/resource"
	"github.com/ekristen/libnuke/pkg/types"

	"github.com/ekristen/aws-nuke/v3/pkg/nuke"
)

const IoTWirelessDeviceImportTaskResource = "IoTWirelessDeviceImportTask"

// IoTWirelessDeviceImportTaskClient is the interface for the iotwireless operations used by the
// IoTWirelessDeviceImportTask lister and resource. It exists so the List and Remove paths can be
// exercised with a mock.
type IoTWirelessDeviceImportTaskClient interface {
	ListWirelessDeviceImportTasks(ctx context.Context, params *iotwireless.ListWirelessDeviceImportTasksInput,
		optFns ...func(*iotwireless.Options)) (*iotwireless.ListWirelessDeviceImportTasksOutput, error)
	DeleteWirelessDeviceImportTask(ctx context.Context, params *iotwireless.DeleteWirelessDeviceImportTaskInput,
		optFns ...func(*iotwireless.Options)) (*iotwireless.DeleteWirelessDeviceImportTaskOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     IoTWirelessDeviceImportTaskResource,
		Scope:    nuke.Account,
		Resource: &IoTWirelessDeviceImportTask{},
		Lister:   &IoTWirelessDeviceImportTaskLister{},
	})
}

type IoTWirelessDeviceImportTaskLister struct {
	mockSvc IoTWirelessDeviceImportTaskClient
}

func (l *IoTWirelessDeviceImportTaskLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc IoTWirelessDeviceImportTaskClient
	if l.mockSvc != nil {
		svc = l.mockSvc
	} else {
		svc = iotwireless.NewFromConfig(*opts.Config)
	}

	var resources []resource.Resource

	params := &iotwireless.ListWirelessDeviceImportTasksInput{}

	for {
		resp, err := svc.ListWirelessDeviceImportTasks(ctx, params)
		if err != nil {
			return nil, err
		}

		for i := range resp.WirelessDeviceImportTaskList {
			item := &resp.WirelessDeviceImportTaskList[i]
			resources = append(resources, &IoTWirelessDeviceImportTask{
				svc:             svc,
				ID:              item.Id,
				ARN:             item.Arn,
				DestinationName: item.DestinationName,
				Status:          string(item.Status),
				CreatedAt:       item.CreationTime,
			})
		}

		if resp.NextToken == nil || *resp.NextToken == "" {
			break
		}
		params.NextToken = resp.NextToken
	}

	return resources, nil
}

type IoTWirelessDeviceImportTask struct {
	svc             IoTWirelessDeviceImportTaskClient
	ID              *string
	ARN             *string
	DestinationName *string
	Status          string
	CreatedAt       *time.Time
}

func (r *IoTWirelessDeviceImportTask) Filter() error {
	if r.Status == string(iotwirelesstypes.ImportTaskStatusDeleting) {
		return fmt.Errorf("already being deleted")
	}
	return nil
}

func (r *IoTWirelessDeviceImportTask) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteWirelessDeviceImportTask(ctx, &iotwireless.DeleteWirelessDeviceImportTaskInput{
		Id: r.ID,
	})
	return err
}

func (r *IoTWirelessDeviceImportTask) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *IoTWirelessDeviceImportTask) String() string {
	return *r.ID
}
