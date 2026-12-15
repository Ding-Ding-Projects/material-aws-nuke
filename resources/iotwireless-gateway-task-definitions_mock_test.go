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

type mockIoTWirelessGatewayTaskDefinitionClient struct {
	mock.Mock
}

func (m *mockIoTWirelessGatewayTaskDefinitionClient) ListWirelessGatewayTaskDefinitions(
	ctx context.Context, params *iotwireless.ListWirelessGatewayTaskDefinitionsInput, _ ...func(*iotwireless.Options),
) (*iotwireless.ListWirelessGatewayTaskDefinitionsOutput, error) {
	args := m.Called(ctx, params)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*iotwireless.ListWirelessGatewayTaskDefinitionsOutput), args.Error(1)
}

func (m *mockIoTWirelessGatewayTaskDefinitionClient) DeleteWirelessGatewayTaskDefinition(
	ctx context.Context, params *iotwireless.DeleteWirelessGatewayTaskDefinitionInput, _ ...func(*iotwireless.Options),
) (*iotwireless.DeleteWirelessGatewayTaskDefinitionOutput, error) {
	args := m.Called(ctx, params)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*iotwireless.DeleteWirelessGatewayTaskDefinitionOutput), args.Error(1)
}

func Test_Mock_IoTWirelessGatewayTaskDefinition_List(t *testing.T) {
	a := assert.New(t)

	mockSvc := new(mockIoTWirelessGatewayTaskDefinitionClient)
	firstPage := mock.MatchedBy(func(in *iotwireless.ListWirelessGatewayTaskDefinitionsInput) bool {
		return in.NextToken == nil
	})
	secondPage := mock.MatchedBy(func(in *iotwireless.ListWirelessGatewayTaskDefinitionsInput) bool {
		return ptr.ToString(in.NextToken) == "IoTWirelessGatewayTaskDefinition-page-2"
	})

	page1 := &iotwireless.ListWirelessGatewayTaskDefinitionsOutput{
		TaskDefinitions: []iotwirelesstypes.UpdateWirelessGatewayTaskEntry{{
			Id:  ptr.String("test-id"),
			Arn: ptr.String("test-arn"),
		}},
		NextToken: ptr.String("IoTWirelessGatewayTaskDefinition-page-2"),
	}
	page2 := &iotwireless.ListWirelessGatewayTaskDefinitionsOutput{
		TaskDefinitions: []iotwirelesstypes.UpdateWirelessGatewayTaskEntry{{
			Id: ptr.String("test-id-2"),
		}},
	}

	mockSvc.On("ListWirelessGatewayTaskDefinitions", mock.Anything, firstPage).Return(page1, nil).Once()
	mockSvc.On("ListWirelessGatewayTaskDefinitions", mock.Anything, secondPage).Return(page2, nil).Once()

	lister := IoTWirelessGatewayTaskDefinitionLister{mockSvc: mockSvc}

	resources, err := lister.List(context.TODO(), testListerOpts)
	a.Nil(err)
	a.Len(resources, 2)

	first := resources[0].(*IoTWirelessGatewayTaskDefinition)
	a.Equal("test-id", *first.ID)
	a.Equal("test-arn", *first.ARN)

	second := resources[1].(*IoTWirelessGatewayTaskDefinition)
	a.Equal("test-id-2", *second.ID)
	mockSvc.AssertExpectations(t)
}

func Test_Mock_IoTWirelessGatewayTaskDefinition_Remove(t *testing.T) {
	a := assert.New(t)

	mockSvc := new(mockIoTWirelessGatewayTaskDefinitionClient)
	resource := IoTWirelessGatewayTaskDefinition{
		svc: mockSvc,
		ID:  ptr.String("test-id"),
		ARN: ptr.String("test-arn"),
	}

	mockSvc.On("DeleteWirelessGatewayTaskDefinition", mock.Anything, &iotwireless.DeleteWirelessGatewayTaskDefinitionInput{
		Id: resource.ID,
	}).Return(&iotwireless.DeleteWirelessGatewayTaskDefinitionOutput{}, nil)

	err := resource.Remove(context.TODO())
	a.Nil(err)
	mockSvc.AssertExpectations(t)
}

func Test_IoTWirelessGatewayTaskDefinition_Properties(t *testing.T) {
	a := assert.New(t)
	resource := IoTWirelessGatewayTaskDefinition{
		ID:  ptr.String("test-id"),
		ARN: ptr.String("test-arn"),
	}

	props := resource.Properties()
	a.Equal("test-id", props.Get("ID"))
	a.Equal("test-arn", props.Get("ARN"))

	a.Equal("test-id", resource.String())
}
