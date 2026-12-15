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

type mockIoTWirelessGatewayClient struct {
	mock.Mock
}

func (m *mockIoTWirelessGatewayClient) ListWirelessGateways(
	ctx context.Context, params *iotwireless.ListWirelessGatewaysInput, _ ...func(*iotwireless.Options),
) (*iotwireless.ListWirelessGatewaysOutput, error) {
	args := m.Called(ctx, params)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*iotwireless.ListWirelessGatewaysOutput), args.Error(1)
}

func (m *mockIoTWirelessGatewayClient) DeleteWirelessGateway(
	ctx context.Context, params *iotwireless.DeleteWirelessGatewayInput, _ ...func(*iotwireless.Options),
) (*iotwireless.DeleteWirelessGatewayOutput, error) {
	args := m.Called(ctx, params)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*iotwireless.DeleteWirelessGatewayOutput), args.Error(1)
}

func Test_Mock_IoTWirelessGateway_List(t *testing.T) {
	a := assert.New(t)

	mockSvc := new(mockIoTWirelessGatewayClient)
	firstPage := mock.MatchedBy(func(in *iotwireless.ListWirelessGatewaysInput) bool {
		return in.NextToken == nil
	})
	secondPage := mock.MatchedBy(func(in *iotwireless.ListWirelessGatewaysInput) bool {
		return ptr.ToString(in.NextToken) == "IoTWirelessGateway-page-2"
	})

	page1 := &iotwireless.ListWirelessGatewaysOutput{
		WirelessGatewayList: []iotwirelesstypes.WirelessGatewayStatistics{{
			Id:          ptr.String("test-id"),
			Name:        ptr.String("test-name"),
			Arn:         ptr.String("test-arn"),
			Description: ptr.String("test-description"),
		}},
		NextToken: ptr.String("IoTWirelessGateway-page-2"),
	}
	page2 := &iotwireless.ListWirelessGatewaysOutput{
		WirelessGatewayList: []iotwirelesstypes.WirelessGatewayStatistics{{
			Id: ptr.String("test-id-2"),
		}},
	}

	mockSvc.On("ListWirelessGateways", mock.Anything, firstPage).Return(page1, nil).Once()
	mockSvc.On("ListWirelessGateways", mock.Anything, secondPage).Return(page2, nil).Once()

	lister := IoTWirelessGatewayLister{mockSvc: mockSvc}

	resources, err := lister.List(context.TODO(), testListerOpts)
	a.Nil(err)
	a.Len(resources, 2)

	first := resources[0].(*IoTWirelessGateway)
	a.Equal("test-id", *first.ID)
	a.Equal("test-name", *first.Name)
	a.Equal("test-arn", *first.ARN)
	a.Equal("test-description", *first.Description)

	second := resources[1].(*IoTWirelessGateway)
	a.Equal("test-id-2", *second.ID)
	mockSvc.AssertExpectations(t)
}

func Test_Mock_IoTWirelessGateway_Remove(t *testing.T) {
	a := assert.New(t)

	mockSvc := new(mockIoTWirelessGatewayClient)
	resource := IoTWirelessGateway{
		svc:         mockSvc,
		ID:          ptr.String("test-id"),
		Name:        ptr.String("test-name"),
		ARN:         ptr.String("test-arn"),
		Description: ptr.String("test-description"),
	}

	mockSvc.On("DeleteWirelessGateway", mock.Anything, &iotwireless.DeleteWirelessGatewayInput{
		Id: resource.ID,
	}).Return(&iotwireless.DeleteWirelessGatewayOutput{}, nil)

	err := resource.Remove(context.TODO())
	a.Nil(err)
	mockSvc.AssertExpectations(t)
}

func Test_IoTWirelessGateway_Properties(t *testing.T) {
	a := assert.New(t)
	resource := IoTWirelessGateway{
		ID:          ptr.String("test-id"),
		Name:        ptr.String("test-name"),
		ARN:         ptr.String("test-arn"),
		Description: ptr.String("test-description"),
	}

	props := resource.Properties()
	a.Equal("test-id", props.Get("ID"))
	a.Equal("test-name", props.Get("Name"))
	a.Equal("test-arn", props.Get("ARN"))
	a.Equal("test-description", props.Get("Description"))

	a.Equal("test-name", resource.String())
}
