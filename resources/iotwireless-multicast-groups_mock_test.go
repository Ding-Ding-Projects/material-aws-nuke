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

type mockIoTWirelessMulticastGroupClient struct {
	mock.Mock
}

func (m *mockIoTWirelessMulticastGroupClient) ListMulticastGroups(
	ctx context.Context, params *iotwireless.ListMulticastGroupsInput, _ ...func(*iotwireless.Options),
) (*iotwireless.ListMulticastGroupsOutput, error) {
	args := m.Called(ctx, params)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*iotwireless.ListMulticastGroupsOutput), args.Error(1)
}

func (m *mockIoTWirelessMulticastGroupClient) DeleteMulticastGroup(
	ctx context.Context, params *iotwireless.DeleteMulticastGroupInput, _ ...func(*iotwireless.Options),
) (*iotwireless.DeleteMulticastGroupOutput, error) {
	args := m.Called(ctx, params)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*iotwireless.DeleteMulticastGroupOutput), args.Error(1)
}

func Test_Mock_IoTWirelessMulticastGroup_List(t *testing.T) {
	a := assert.New(t)

	mockSvc := new(mockIoTWirelessMulticastGroupClient)
	firstPage := mock.MatchedBy(func(in *iotwireless.ListMulticastGroupsInput) bool {
		return in.NextToken == nil
	})
	secondPage := mock.MatchedBy(func(in *iotwireless.ListMulticastGroupsInput) bool {
		return ptr.ToString(in.NextToken) == "IoTWirelessMulticastGroup-page-2"
	})

	page1 := &iotwireless.ListMulticastGroupsOutput{
		MulticastGroupList: []iotwirelesstypes.MulticastGroup{{
			Id:   ptr.String("test-id"),
			Name: ptr.String("test-name"),
			Arn:  ptr.String("test-arn"),
		}},
		NextToken: ptr.String("IoTWirelessMulticastGroup-page-2"),
	}
	page2 := &iotwireless.ListMulticastGroupsOutput{
		MulticastGroupList: []iotwirelesstypes.MulticastGroup{{
			Id: ptr.String("test-id-2"),
		}},
	}

	mockSvc.On("ListMulticastGroups", mock.Anything, firstPage).Return(page1, nil).Once()
	mockSvc.On("ListMulticastGroups", mock.Anything, secondPage).Return(page2, nil).Once()

	lister := IoTWirelessMulticastGroupLister{mockSvc: mockSvc}

	resources, err := lister.List(context.TODO(), testListerOpts)
	a.Nil(err)
	a.Len(resources, 2)

	first := resources[0].(*IoTWirelessMulticastGroup)
	a.Equal("test-id", *first.ID)
	a.Equal("test-name", *first.Name)
	a.Equal("test-arn", *first.ARN)

	second := resources[1].(*IoTWirelessMulticastGroup)
	a.Equal("test-id-2", *second.ID)
	mockSvc.AssertExpectations(t)
}

func Test_Mock_IoTWirelessMulticastGroup_Remove(t *testing.T) {
	a := assert.New(t)

	mockSvc := new(mockIoTWirelessMulticastGroupClient)
	resource := IoTWirelessMulticastGroup{
		svc:  mockSvc,
		ID:   ptr.String("test-id"),
		Name: ptr.String("test-name"),
		ARN:  ptr.String("test-arn"),
	}

	mockSvc.On("DeleteMulticastGroup", mock.Anything, &iotwireless.DeleteMulticastGroupInput{
		Id: resource.ID,
	}).Return(&iotwireless.DeleteMulticastGroupOutput{}, nil)

	err := resource.Remove(context.TODO())
	a.Nil(err)
	mockSvc.AssertExpectations(t)
}

func Test_IoTWirelessMulticastGroup_Properties(t *testing.T) {
	a := assert.New(t)
	resource := IoTWirelessMulticastGroup{
		ID:   ptr.String("test-id"),
		Name: ptr.String("test-name"),
		ARN:  ptr.String("test-arn"),
	}

	props := resource.Properties()
	a.Equal("test-id", props.Get("ID"))
	a.Equal("test-name", props.Get("Name"))
	a.Equal("test-arn", props.Get("ARN"))

	a.Equal("test-name", resource.String())
}
