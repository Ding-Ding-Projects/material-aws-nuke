package resources

import (
	"context"
	"testing"

	"github.com/gotidy/ptr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"github.com/aws/aws-sdk-go-v2/service/iotwireless"
	iotwirelesstypes "github.com/aws/aws-sdk-go-v2/service/iotwireless/types"
)

type mockIoTWirelessDeviceClient struct {
	mock.Mock
}

func (m *mockIoTWirelessDeviceClient) ListWirelessDevices(
	ctx context.Context, params *iotwireless.ListWirelessDevicesInput, _ ...func(*iotwireless.Options),
) (*iotwireless.ListWirelessDevicesOutput, error) {
	args := m.Called(ctx, params)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*iotwireless.ListWirelessDevicesOutput), args.Error(1)
}

func (m *mockIoTWirelessDeviceClient) DeleteWirelessDevice(
	ctx context.Context, params *iotwireless.DeleteWirelessDeviceInput, _ ...func(*iotwireless.Options),
) (*iotwireless.DeleteWirelessDeviceOutput, error) {
	args := m.Called(ctx, params)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*iotwireless.DeleteWirelessDeviceOutput), args.Error(1)
}

func Test_Mock_IoTWirelessDevice_List(t *testing.T) {
	a := assert.New(t)

	mockSvc := new(mockIoTWirelessDeviceClient)
	firstPage := mock.MatchedBy(func(in *iotwireless.ListWirelessDevicesInput) bool {
		return in.NextToken == nil
	})
	secondPage := mock.MatchedBy(func(in *iotwireless.ListWirelessDevicesInput) bool {
		return ptr.ToString(in.NextToken) == "IoTWirelessDevice-page-2"
	})

	page1 := &iotwireless.ListWirelessDevicesOutput{
		WirelessDeviceList: []iotwirelesstypes.WirelessDeviceStatistics{{
			Id:              ptr.String("test-id"),
			Name:            ptr.String("test-name"),
			Arn:             ptr.String("test-arn"),
			Type:            iotwirelesstypes.WirelessDeviceTypeLoRaWAN,
			DestinationName: ptr.String("test-destination-name"),
		}},
		NextToken: ptr.String("IoTWirelessDevice-page-2"),
	}
	page2 := &iotwireless.ListWirelessDevicesOutput{
		WirelessDeviceList: []iotwirelesstypes.WirelessDeviceStatistics{{
			Id: ptr.String("test-id-2"),
		}},
	}

	mockSvc.On("ListWirelessDevices", mock.Anything, firstPage).Return(page1, nil).Once()
	mockSvc.On("ListWirelessDevices", mock.Anything, secondPage).Return(page2, nil).Once()

	lister := IoTWirelessDeviceLister{mockSvc: mockSvc}

	resources, err := lister.List(context.TODO(), testListerOpts)
	a.Nil(err)
	a.Len(resources, 2)

	first := resources[0].(*IoTWirelessDevice)
	a.Equal("test-id", *first.ID)
	a.Equal("test-name", *first.Name)
	a.Equal("test-arn", *first.ARN)
	a.Equal(string(iotwirelesstypes.WirelessDeviceTypeLoRaWAN), first.Type)
	a.Equal("test-destination-name", *first.DestinationName)

	second := resources[1].(*IoTWirelessDevice)
	a.Equal("test-id-2", *second.ID)
	mockSvc.AssertExpectations(t)
}

func Test_Mock_IoTWirelessDevice_Remove(t *testing.T) {
	a := assert.New(t)

	mockSvc := new(mockIoTWirelessDeviceClient)
	resource := IoTWirelessDevice{
		svc:             mockSvc,
		ID:              ptr.String("test-id"),
		Name:            ptr.String("test-name"),
		ARN:             ptr.String("test-arn"),
		Type:            string(iotwirelesstypes.WirelessDeviceTypeLoRaWAN),
		DestinationName: ptr.String("test-destination-name"),
	}

	mockSvc.On("DeleteWirelessDevice", mock.Anything, &iotwireless.DeleteWirelessDeviceInput{
		Id: resource.ID,
	}).Return(&iotwireless.DeleteWirelessDeviceOutput{}, nil)

	err := resource.Remove(context.TODO())
	a.Nil(err)
	mockSvc.AssertExpectations(t)
}

func Test_IoTWirelessDevice_Properties(t *testing.T) {
	a := assert.New(t)
	resource := IoTWirelessDevice{
		ID:              ptr.String("test-id"),
		Name:            ptr.String("test-name"),
		ARN:             ptr.String("test-arn"),
		Type:            string(iotwirelesstypes.WirelessDeviceTypeLoRaWAN),
		DestinationName: ptr.String("test-destination-name"),
	}

	props := resource.Properties()
	a.Equal("test-id", props.Get("ID"))
	a.Equal("test-name", props.Get("Name"))
	a.Equal("test-arn", props.Get("ARN"))
	a.Equal(string(iotwirelesstypes.WirelessDeviceTypeLoRaWAN), props.Get("Type"))
	a.Equal("test-destination-name", props.Get("DestinationName"))

	a.Equal("test-name", resource.String())
}
