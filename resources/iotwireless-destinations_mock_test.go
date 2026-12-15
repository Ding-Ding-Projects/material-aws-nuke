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

type mockIoTWirelessDestinationClient struct {
	mock.Mock
}

func (m *mockIoTWirelessDestinationClient) ListDestinations(
	ctx context.Context, params *iotwireless.ListDestinationsInput, _ ...func(*iotwireless.Options),
) (*iotwireless.ListDestinationsOutput, error) {
	args := m.Called(ctx, params)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*iotwireless.ListDestinationsOutput), args.Error(1)
}

func (m *mockIoTWirelessDestinationClient) DeleteDestination(
	ctx context.Context, params *iotwireless.DeleteDestinationInput, _ ...func(*iotwireless.Options),
) (*iotwireless.DeleteDestinationOutput, error) {
	args := m.Called(ctx, params)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*iotwireless.DeleteDestinationOutput), args.Error(1)
}

func Test_Mock_IoTWirelessDestination_List(t *testing.T) {
	a := assert.New(t)

	mockSvc := new(mockIoTWirelessDestinationClient)
	firstPage := mock.MatchedBy(func(in *iotwireless.ListDestinationsInput) bool {
		return in.NextToken == nil
	})
	secondPage := mock.MatchedBy(func(in *iotwireless.ListDestinationsInput) bool {
		return ptr.ToString(in.NextToken) == "IoTWirelessDestination-page-2"
	})

	page1 := &iotwireless.ListDestinationsOutput{
		DestinationList: []iotwirelesstypes.Destinations{{
			Name:           ptr.String("test-name"),
			Arn:            ptr.String("test-arn"),
			Expression:     ptr.String("test-expression"),
			ExpressionType: iotwirelesstypes.ExpressionTypeRuleName,
			RoleArn:        ptr.String("test-role-arn"),
			Description:    ptr.String("test-description"),
		}},
		NextToken: ptr.String("IoTWirelessDestination-page-2"),
	}
	page2 := &iotwireless.ListDestinationsOutput{
		DestinationList: []iotwirelesstypes.Destinations{{
			Name: ptr.String("test-name-2"),
		}},
	}

	mockSvc.On("ListDestinations", mock.Anything, firstPage).Return(page1, nil).Once()
	mockSvc.On("ListDestinations", mock.Anything, secondPage).Return(page2, nil).Once()

	lister := IoTWirelessDestinationLister{mockSvc: mockSvc}

	resources, err := lister.List(context.TODO(), testListerOpts)
	a.Nil(err)
	a.Len(resources, 2)

	first := resources[0].(*IoTWirelessDestination)
	a.Equal("test-name", *first.Name)
	a.Equal("test-arn", *first.ARN)
	a.Equal("test-expression", *first.Expression)
	a.Equal(string(iotwirelesstypes.ExpressionTypeRuleName), first.ExpressionType)
	a.Equal("test-role-arn", *first.RoleARN)
	a.Equal("test-description", *first.Description)

	second := resources[1].(*IoTWirelessDestination)
	a.Equal("test-name-2", *second.Name)
	mockSvc.AssertExpectations(t)
}

func Test_Mock_IoTWirelessDestination_Remove(t *testing.T) {
	a := assert.New(t)

	mockSvc := new(mockIoTWirelessDestinationClient)
	resource := IoTWirelessDestination{
		svc:            mockSvc,
		Name:           ptr.String("test-name"),
		ARN:            ptr.String("test-arn"),
		Expression:     ptr.String("test-expression"),
		ExpressionType: string(iotwirelesstypes.ExpressionTypeRuleName),
		RoleARN:        ptr.String("test-role-arn"),
		Description:    ptr.String("test-description"),
	}

	mockSvc.On("DeleteDestination", mock.Anything, &iotwireless.DeleteDestinationInput{
		Name: resource.Name,
	}).Return(&iotwireless.DeleteDestinationOutput{}, nil)

	err := resource.Remove(context.TODO())
	a.Nil(err)
	mockSvc.AssertExpectations(t)
}

func Test_IoTWirelessDestination_Properties(t *testing.T) {
	a := assert.New(t)
	resource := IoTWirelessDestination{
		Name:           ptr.String("test-name"),
		ARN:            ptr.String("test-arn"),
		Expression:     ptr.String("test-expression"),
		ExpressionType: string(iotwirelesstypes.ExpressionTypeRuleName),
		RoleARN:        ptr.String("test-role-arn"),
		Description:    ptr.String("test-description"),
	}

	props := resource.Properties()
	a.Equal("test-name", props.Get("Name"))
	a.Equal("test-arn", props.Get("ARN"))
	a.Equal("test-expression", props.Get("Expression"))
	a.Equal(string(iotwirelesstypes.ExpressionTypeRuleName), props.Get("ExpressionType"))
	a.Equal("test-role-arn", props.Get("RoleARN"))
	a.Equal("test-description", props.Get("Description"))

	a.Equal("test-name", resource.String())
}
