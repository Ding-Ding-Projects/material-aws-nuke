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

type mockIoTWirelessFuotaTaskClient struct {
	mock.Mock
}

func (m *mockIoTWirelessFuotaTaskClient) ListFuotaTasks(
	ctx context.Context, params *iotwireless.ListFuotaTasksInput, _ ...func(*iotwireless.Options),
) (*iotwireless.ListFuotaTasksOutput, error) {
	args := m.Called(ctx, params)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*iotwireless.ListFuotaTasksOutput), args.Error(1)
}

func (m *mockIoTWirelessFuotaTaskClient) DeleteFuotaTask(
	ctx context.Context, params *iotwireless.DeleteFuotaTaskInput, _ ...func(*iotwireless.Options),
) (*iotwireless.DeleteFuotaTaskOutput, error) {
	args := m.Called(ctx, params)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*iotwireless.DeleteFuotaTaskOutput), args.Error(1)
}

func Test_Mock_IoTWirelessFuotaTask_List(t *testing.T) {
	a := assert.New(t)

	mockSvc := new(mockIoTWirelessFuotaTaskClient)
	firstPage := mock.MatchedBy(func(in *iotwireless.ListFuotaTasksInput) bool {
		return in.NextToken == nil
	})
	secondPage := mock.MatchedBy(func(in *iotwireless.ListFuotaTasksInput) bool {
		return ptr.ToString(in.NextToken) == "IoTWirelessFuotaTask-page-2"
	})

	page1 := &iotwireless.ListFuotaTasksOutput{
		FuotaTaskList: []iotwirelesstypes.FuotaTask{{
			Id:   ptr.String("test-id"),
			Name: ptr.String("test-name"),
			Arn:  ptr.String("test-arn"),
		}},
		NextToken: ptr.String("IoTWirelessFuotaTask-page-2"),
	}
	page2 := &iotwireless.ListFuotaTasksOutput{
		FuotaTaskList: []iotwirelesstypes.FuotaTask{{
			Id: ptr.String("test-id-2"),
		}},
	}

	mockSvc.On("ListFuotaTasks", mock.Anything, firstPage).Return(page1, nil).Once()
	mockSvc.On("ListFuotaTasks", mock.Anything, secondPage).Return(page2, nil).Once()

	lister := IoTWirelessFuotaTaskLister{mockSvc: mockSvc}

	resources, err := lister.List(context.TODO(), testListerOpts)
	a.Nil(err)
	a.Len(resources, 2)

	first := resources[0].(*IoTWirelessFuotaTask)
	a.Equal("test-id", *first.ID)
	a.Equal("test-name", *first.Name)
	a.Equal("test-arn", *first.ARN)

	second := resources[1].(*IoTWirelessFuotaTask)
	a.Equal("test-id-2", *second.ID)
	mockSvc.AssertExpectations(t)
}

func Test_Mock_IoTWirelessFuotaTask_Remove(t *testing.T) {
	a := assert.New(t)

	mockSvc := new(mockIoTWirelessFuotaTaskClient)
	resource := IoTWirelessFuotaTask{
		svc:  mockSvc,
		ID:   ptr.String("test-id"),
		Name: ptr.String("test-name"),
		ARN:  ptr.String("test-arn"),
	}

	mockSvc.On("DeleteFuotaTask", mock.Anything, &iotwireless.DeleteFuotaTaskInput{
		Id: resource.ID,
	}).Return(&iotwireless.DeleteFuotaTaskOutput{}, nil)

	err := resource.Remove(context.TODO())
	a.Nil(err)
	mockSvc.AssertExpectations(t)
}

func Test_IoTWirelessFuotaTask_Properties(t *testing.T) {
	a := assert.New(t)
	resource := IoTWirelessFuotaTask{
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
