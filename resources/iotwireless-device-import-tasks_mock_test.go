package resources

import (
	"context"
	"testing"
	"time"

	"github.com/gotidy/ptr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"github.com/aws/aws-sdk-go-v2/service/iotwireless"
	iotwirelesstypes "github.com/aws/aws-sdk-go-v2/service/iotwireless/types"
)

type mockIoTWirelessDeviceImportTaskClient struct {
	mock.Mock
}

func (m *mockIoTWirelessDeviceImportTaskClient) ListWirelessDeviceImportTasks(
	ctx context.Context, params *iotwireless.ListWirelessDeviceImportTasksInput, _ ...func(*iotwireless.Options),
) (*iotwireless.ListWirelessDeviceImportTasksOutput, error) {
	args := m.Called(ctx, params)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*iotwireless.ListWirelessDeviceImportTasksOutput), args.Error(1)
}

func (m *mockIoTWirelessDeviceImportTaskClient) DeleteWirelessDeviceImportTask(
	ctx context.Context, params *iotwireless.DeleteWirelessDeviceImportTaskInput, _ ...func(*iotwireless.Options),
) (*iotwireless.DeleteWirelessDeviceImportTaskOutput, error) {
	args := m.Called(ctx, params)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*iotwireless.DeleteWirelessDeviceImportTaskOutput), args.Error(1)
}

func Test_Mock_IoTWirelessDeviceImportTask_List(t *testing.T) {
	a := assert.New(t)
	now := time.Now().UTC().Truncate(time.Second)

	mockSvc := new(mockIoTWirelessDeviceImportTaskClient)
	firstPage := mock.MatchedBy(func(in *iotwireless.ListWirelessDeviceImportTasksInput) bool {
		return in.NextToken == nil
	})
	secondPage := mock.MatchedBy(func(in *iotwireless.ListWirelessDeviceImportTasksInput) bool {
		return ptr.ToString(in.NextToken) == "IoTWirelessDeviceImportTask-page-2"
	})

	page1 := &iotwireless.ListWirelessDeviceImportTasksOutput{
		WirelessDeviceImportTaskList: []iotwirelesstypes.WirelessDeviceImportTask{{
			Id:              ptr.String("test-id"),
			Arn:             ptr.String("test-arn"),
			DestinationName: ptr.String("test-destination-name"),
			Status:          iotwirelesstypes.ImportTaskStatusComplete,
			CreationTime:    ptr.Time(now),
		}},
		NextToken: ptr.String("IoTWirelessDeviceImportTask-page-2"),
	}
	page2 := &iotwireless.ListWirelessDeviceImportTasksOutput{
		WirelessDeviceImportTaskList: []iotwirelesstypes.WirelessDeviceImportTask{{
			Id: ptr.String("test-id-2"),
		}},
	}

	mockSvc.On("ListWirelessDeviceImportTasks", mock.Anything, firstPage).Return(page1, nil).Once()
	mockSvc.On("ListWirelessDeviceImportTasks", mock.Anything, secondPage).Return(page2, nil).Once()

	lister := IoTWirelessDeviceImportTaskLister{mockSvc: mockSvc}

	resources, err := lister.List(context.TODO(), testListerOpts)
	a.Nil(err)
	a.Len(resources, 2)

	first := resources[0].(*IoTWirelessDeviceImportTask)
	a.Equal("test-id", *first.ID)
	a.Equal("test-arn", *first.ARN)
	a.Equal("test-destination-name", *first.DestinationName)
	a.Equal(string(iotwirelesstypes.ImportTaskStatusComplete), first.Status)
	a.Equal(now, *first.CreatedAt)

	second := resources[1].(*IoTWirelessDeviceImportTask)
	a.Equal("test-id-2", *second.ID)
	mockSvc.AssertExpectations(t)
}

func Test_Mock_IoTWirelessDeviceImportTask_Remove(t *testing.T) {
	a := assert.New(t)
	now := time.Now().UTC().Truncate(time.Second)

	mockSvc := new(mockIoTWirelessDeviceImportTaskClient)
	resource := IoTWirelessDeviceImportTask{
		svc:             mockSvc,
		ID:              ptr.String("test-id"),
		ARN:             ptr.String("test-arn"),
		DestinationName: ptr.String("test-destination-name"),
		Status:          string(iotwirelesstypes.ImportTaskStatusComplete),
		CreatedAt:       ptr.Time(now),
	}

	mockSvc.On("DeleteWirelessDeviceImportTask", mock.Anything, &iotwireless.DeleteWirelessDeviceImportTaskInput{
		Id: resource.ID,
	}).Return(&iotwireless.DeleteWirelessDeviceImportTaskOutput{}, nil)

	err := resource.Remove(context.TODO())
	a.Nil(err)
	mockSvc.AssertExpectations(t)
}

func Test_IoTWirelessDeviceImportTask_Properties(t *testing.T) {
	a := assert.New(t)
	now := time.Now().UTC().Truncate(time.Second)

	resource := IoTWirelessDeviceImportTask{
		ID:              ptr.String("test-id"),
		ARN:             ptr.String("test-arn"),
		DestinationName: ptr.String("test-destination-name"),
		Status:          string(iotwirelesstypes.ImportTaskStatusComplete),
		CreatedAt:       ptr.Time(now),
	}

	props := resource.Properties()
	a.Equal("test-id", props.Get("ID"))
	a.Equal("test-arn", props.Get("ARN"))
	a.Equal("test-destination-name", props.Get("DestinationName"))
	a.Equal(string(iotwirelesstypes.ImportTaskStatusComplete), props.Get("Status"))
	a.Equal(now.Format(time.RFC3339), props.Get("CreatedAt"))

	a.Equal("test-id", resource.String())
}

func Test_IoTWirelessDeviceImportTask_Filter(t *testing.T) {
	a := assert.New(t)

	filtered := IoTWirelessDeviceImportTask{Status: string(iotwirelesstypes.ImportTaskStatusDeleting)}
	err := filtered.Filter()
	a.NotNil(err)
	a.Contains(err.Error(), "already being deleted")

	kept := IoTWirelessDeviceImportTask{Status: string(iotwirelesstypes.ImportTaskStatusComplete)}
	a.Nil(kept.Filter())
}
