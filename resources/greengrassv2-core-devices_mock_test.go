package resources

import (
	"context"
	"testing"
	"time"

	"github.com/gotidy/ptr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"github.com/aws/aws-sdk-go-v2/service/greengrassv2"
	greengrassv2types "github.com/aws/aws-sdk-go-v2/service/greengrassv2/types"
)

type mockGreengrassV2CoreDeviceClient struct {
	mock.Mock
}

func (m *mockGreengrassV2CoreDeviceClient) ListCoreDevices(
	ctx context.Context, params *greengrassv2.ListCoreDevicesInput, _ ...func(*greengrassv2.Options),
) (*greengrassv2.ListCoreDevicesOutput, error) {
	args := m.Called(ctx, params)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*greengrassv2.ListCoreDevicesOutput), args.Error(1)
}

func (m *mockGreengrassV2CoreDeviceClient) DeleteCoreDevice(
	ctx context.Context, params *greengrassv2.DeleteCoreDeviceInput, _ ...func(*greengrassv2.Options),
) (*greengrassv2.DeleteCoreDeviceOutput, error) {
	args := m.Called(ctx, params)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*greengrassv2.DeleteCoreDeviceOutput), args.Error(1)
}

func Test_Mock_GreengrassV2CoreDevice_List(t *testing.T) {
	a := assert.New(t)
	now := time.Now().UTC().Truncate(time.Second)

	mockSvc := new(mockGreengrassV2CoreDeviceClient)
	firstPage := mock.MatchedBy(func(in *greengrassv2.ListCoreDevicesInput) bool {
		return in.NextToken == nil
	})
	secondPage := mock.MatchedBy(func(in *greengrassv2.ListCoreDevicesInput) bool {
		return ptr.ToString(in.NextToken) == "GreengrassV2CoreDevice-page-2"
	})

	page1 := &greengrassv2.ListCoreDevicesOutput{
		CoreDevices: []greengrassv2types.CoreDevice{{
			CoreDeviceThingName:       ptr.String("test-name"),
			Status:                    greengrassv2types.CoreDeviceStatusHealthy,
			Platform:                  ptr.String("test-platform"),
			Architecture:              ptr.String("test-architecture"),
			Runtime:                   ptr.String("test-runtime"),
			LastStatusUpdateTimestamp: ptr.Time(now),
		}},
		NextToken: ptr.String("GreengrassV2CoreDevice-page-2"),
	}
	page2 := &greengrassv2.ListCoreDevicesOutput{
		CoreDevices: []greengrassv2types.CoreDevice{{
			CoreDeviceThingName: ptr.String("test-name-2"),
		}},
	}

	mockSvc.On("ListCoreDevices", mock.Anything, firstPage).Return(page1, nil).Once()
	mockSvc.On("ListCoreDevices", mock.Anything, secondPage).Return(page2, nil).Once()

	lister := GreengrassV2CoreDeviceLister{mockSvc: mockSvc}

	resources, err := lister.List(context.TODO(), testListerOpts)
	a.Nil(err)
	a.Len(resources, 2)

	first := resources[0].(*GreengrassV2CoreDevice)
	a.Equal("test-name", *first.Name)
	a.Equal(string(greengrassv2types.CoreDeviceStatusHealthy), first.Status)
	a.Equal("test-platform", *first.Platform)
	a.Equal("test-architecture", *first.Architecture)
	a.Equal("test-runtime", *first.Runtime)
	a.Equal(now, *first.LastStatusUpdate)

	second := resources[1].(*GreengrassV2CoreDevice)
	a.Equal("test-name-2", *second.Name)
	mockSvc.AssertExpectations(t)
}

func Test_Mock_GreengrassV2CoreDevice_Remove(t *testing.T) {
	a := assert.New(t)
	now := time.Now().UTC().Truncate(time.Second)

	mockSvc := new(mockGreengrassV2CoreDeviceClient)
	resource := GreengrassV2CoreDevice{
		svc:              mockSvc,
		Name:             ptr.String("test-name"),
		Status:           string(greengrassv2types.CoreDeviceStatusHealthy),
		Platform:         ptr.String("test-platform"),
		Architecture:     ptr.String("test-architecture"),
		Runtime:          ptr.String("test-runtime"),
		LastStatusUpdate: ptr.Time(now),
	}

	mockSvc.On("DeleteCoreDevice", mock.Anything, &greengrassv2.DeleteCoreDeviceInput{
		CoreDeviceThingName: resource.Name,
	}).Return(&greengrassv2.DeleteCoreDeviceOutput{}, nil)

	err := resource.Remove(context.TODO())
	a.Nil(err)
	mockSvc.AssertExpectations(t)
}

func Test_GreengrassV2CoreDevice_Properties(t *testing.T) {
	a := assert.New(t)
	now := time.Now().UTC().Truncate(time.Second)

	resource := GreengrassV2CoreDevice{
		Name:             ptr.String("test-name"),
		Status:           string(greengrassv2types.CoreDeviceStatusHealthy),
		Platform:         ptr.String("test-platform"),
		Architecture:     ptr.String("test-architecture"),
		Runtime:          ptr.String("test-runtime"),
		LastStatusUpdate: ptr.Time(now),
	}

	props := resource.Properties()
	a.Equal("test-name", props.Get("Name"))
	a.Equal(string(greengrassv2types.CoreDeviceStatusHealthy), props.Get("Status"))
	a.Equal("test-platform", props.Get("Platform"))
	a.Equal("test-architecture", props.Get("Architecture"))
	a.Equal("test-runtime", props.Get("Runtime"))
	a.Equal(now.Format(time.RFC3339), props.Get("LastStatusUpdate"))

	a.Equal("test-name", resource.String())
}
