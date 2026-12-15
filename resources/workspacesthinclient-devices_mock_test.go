package resources

import (
	"context"
	"testing"
	"time"

	"github.com/gotidy/ptr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"github.com/aws/aws-sdk-go-v2/service/workspacesthinclient"
	thinclienttypes "github.com/aws/aws-sdk-go-v2/service/workspacesthinclient/types"
)

type mockWorkSpacesThinClientDeviceClient struct {
	mock.Mock
}

func (m *mockWorkSpacesThinClientDeviceClient) ListDevices(ctx context.Context, params *workspacesthinclient.ListDevicesInput,
	_ ...func(*workspacesthinclient.Options)) (*workspacesthinclient.ListDevicesOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*workspacesthinclient.ListDevicesOutput), args.Error(1)
}

func (m *mockWorkSpacesThinClientDeviceClient) DeleteDevice(ctx context.Context, params *workspacesthinclient.DeleteDeviceInput,
	_ ...func(*workspacesthinclient.Options)) (*workspacesthinclient.DeleteDeviceOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*workspacesthinclient.DeleteDeviceOutput), args.Error(1)
}

func Test_Mock_WorkSpacesThinClientDevice_List(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockWorkSpacesThinClientDeviceClient)

	mockSvc.On("ListDevices", mock.Anything, mock.MatchedBy(func(in *workspacesthinclient.ListDevicesInput) bool {
		return in.NextToken == nil
	})).Return(&workspacesthinclient.ListDevicesOutput{
		Devices: []thinclienttypes.DeviceSummary{
			{Id: ptr.String("dev-1"), Name: ptr.String("lobby"), EnvironmentId: ptr.String("env-1"),
				Status: thinclienttypes.DeviceStatusRegistered},
		},
		NextToken: ptr.String(mockNextPageToken),
	}, nil).Once()

	mockSvc.On("ListDevices", mock.Anything, mock.MatchedBy(func(in *workspacesthinclient.ListDevicesInput) bool {
		return in.NextToken != nil && *in.NextToken == mockNextPageToken
	})).Return(&workspacesthinclient.ListDevicesOutput{
		Devices: []thinclienttypes.DeviceSummary{
			{Id: ptr.String("dev-2"), EnvironmentId: ptr.String("env-1")},
		},
	}, nil).Once()

	lister := WorkSpacesThinClientDeviceLister{mockSvc: mockSvc}
	resources, err := lister.List(context.TODO(), testListerOpts)
	a.Nil(err)
	a.Len(resources, 2)

	first := resources[0].(*WorkSpacesThinClientDevice)
	a.Equal("dev-1", *first.ID)
	a.Equal("env-1", *first.EnvironmentID)
	a.Equal("REGISTERED", first.Status)
	a.Equal("dev-2", resources[1].(*WorkSpacesThinClientDevice).String())
	mockSvc.AssertExpectations(t)
}

func Test_Mock_WorkSpacesThinClientDevice_Remove(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockWorkSpacesThinClientDeviceClient)

	mockSvc.On("DeleteDevice", mock.Anything, &workspacesthinclient.DeleteDeviceInput{
		Id: ptr.String("dev-1"),
	}).Return(&workspacesthinclient.DeleteDeviceOutput{}, nil)

	r := WorkSpacesThinClientDevice{svc: mockSvc, ID: ptr.String("dev-1")}
	a.Nil(r.Remove(context.TODO()))
	mockSvc.AssertExpectations(t)
}

func Test_WorkSpacesThinClientDevice_Properties(t *testing.T) {
	a := assert.New(t)
	now := time.Now().UTC()

	r := WorkSpacesThinClientDevice{
		ID:            ptr.String("dev-1"),
		Name:          ptr.String("lobby"),
		EnvironmentID: ptr.String("env-1"),
		SerialNumber:  ptr.String("SN123"),
		Status:        "REGISTERED",
		CreatedAt:     &now,
	}

	props := r.Properties()
	a.Equal("dev-1", props.Get("ID"))
	a.Equal("lobby", props.Get("Name"))
	a.Equal("env-1", props.Get("EnvironmentID"))
	a.Equal("SN123", props.Get("SerialNumber"))
	a.Equal("REGISTERED", props.Get("Status"))
	a.Equal(now.Format(time.RFC3339), props.Get("CreatedAt"))
	a.Equal("lobby", r.String())
}
