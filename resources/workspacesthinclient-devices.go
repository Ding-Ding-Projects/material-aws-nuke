package resources

import (
	"context"
	"time"

	"github.com/aws/aws-sdk-go-v2/service/workspacesthinclient"

	"github.com/ekristen/libnuke/pkg/registry"
	"github.com/ekristen/libnuke/pkg/resource"
	"github.com/ekristen/libnuke/pkg/types"

	"github.com/ekristen/aws-nuke/v3/pkg/nuke"
)

const WorkSpacesThinClientDeviceResource = "WorkSpacesThinClientDevice"

// WorkSpacesThinClientDeviceClient is the subset of the WorkSpaces Thin Client API used by the
// device lister and resource, so both can be exercised with a mock.
type WorkSpacesThinClientDeviceClient interface {
	ListDevices(ctx context.Context, params *workspacesthinclient.ListDevicesInput,
		optFns ...func(*workspacesthinclient.Options)) (*workspacesthinclient.ListDevicesOutput, error)
	DeleteDevice(ctx context.Context, params *workspacesthinclient.DeleteDeviceInput,
		optFns ...func(*workspacesthinclient.Options)) (*workspacesthinclient.DeleteDeviceOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     WorkSpacesThinClientDeviceResource,
		Scope:    nuke.Account,
		Resource: &WorkSpacesThinClientDevice{},
		Lister:   &WorkSpacesThinClientDeviceLister{},
	})
}

type WorkSpacesThinClientDeviceLister struct {
	mockSvc WorkSpacesThinClientDeviceClient
}

func (l *WorkSpacesThinClientDeviceLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc WorkSpacesThinClientDeviceClient
	if l.mockSvc != nil {
		svc = l.mockSvc
	} else {
		svc = workspacesthinclient.NewFromConfig(*opts.Config)
	}

	var resources []resource.Resource

	paginator := workspacesthinclient.NewListDevicesPaginator(svc, &workspacesthinclient.ListDevicesInput{})

	for paginator.HasMorePages() {
		resp, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for i := range resp.Devices {
			device := &resp.Devices[i]
			resources = append(resources, &WorkSpacesThinClientDevice{
				svc:           svc,
				ID:            device.Id,
				Name:          device.Name,
				ARN:           device.Arn,
				EnvironmentID: device.EnvironmentId,
				SerialNumber:  device.SerialNumber,
				Model:         device.Model,
				Status:        string(device.Status),
				CreatedAt:     device.CreatedAt,
			})
		}
	}

	return resources, nil
}

type WorkSpacesThinClientDevice struct {
	svc           WorkSpacesThinClientDeviceClient
	ID            *string
	Name          *string
	ARN           *string
	EnvironmentID *string
	SerialNumber  *string
	Model         *string
	Status        string
	CreatedAt     *time.Time
}

func (r *WorkSpacesThinClientDevice) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteDevice(ctx, &workspacesthinclient.DeleteDeviceInput{
		Id: r.ID,
	})
	return err
}

func (r *WorkSpacesThinClientDevice) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *WorkSpacesThinClientDevice) String() string {
	if r.Name != nil && *r.Name != "" {
		return *r.Name
	}
	return *r.ID
}
