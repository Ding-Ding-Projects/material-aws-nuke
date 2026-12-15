package resources

import (
	"context"
	"testing"
	"time"

	"github.com/gotidy/ptr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/deadline"
	deadlinetypes "github.com/aws/aws-sdk-go-v2/service/deadline/types"
)

type mockDeadlineQueueClient struct {
	mock.Mock
}

func (m *mockDeadlineQueueClient) ListFarms(ctx context.Context,
	params *deadline.ListFarmsInput, _ ...func(*deadline.Options),
) (*deadline.ListFarmsOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*deadline.ListFarmsOutput), args.Error(1)
}

func (m *mockDeadlineQueueClient) ListQueues(ctx context.Context,
	params *deadline.ListQueuesInput, _ ...func(*deadline.Options),
) (*deadline.ListQueuesOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*deadline.ListQueuesOutput), args.Error(1)
}

func (m *mockDeadlineQueueClient) DeleteQueue(ctx context.Context,
	params *deadline.DeleteQueueInput, _ ...func(*deadline.Options),
) (*deadline.DeleteQueueOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*deadline.DeleteQueueOutput), args.Error(1)
}

func Test_DeadlineQueue_Properties(t *testing.T) {
	a := assert.New(t)
	now := time.Now().UTC().Truncate(time.Second)

	r := &DeadlineQueue{
		ID:        ptr.String("dq-id"),
		FarmID:    ptr.String("dq-farm-id"),
		Name:      ptr.String("dq-name"),
		Status:    "dq-status",
		CreatedAt: &now,
	}

	props := r.Properties()

	a.Equal("dq-id", props.Get("ID"))
	a.Equal("dq-farm-id", props.Get("FarmID"))
	a.Equal("dq-name", props.Get("Name"))
	a.Equal("dq-status", props.Get("Status"))
	a.Equal(now.Format(time.RFC3339), props.Get("CreatedAt"))
}

func Test_DeadlineQueue_String(t *testing.T) {
	a := assert.New(t)

	r := &DeadlineQueue{
		Name: ptr.String("dq-name-string"),
	}

	a.Equal("dq-name-string", r.String())
}

func Test_Mock_DeadlineQueue_Remove(t *testing.T) {
	a := assert.New(t)

	mockSvc := new(mockDeadlineQueueClient)

	r := &DeadlineQueue{
		svc:    mockSvc,
		ID:     ptr.String("dq-id-remove"),
		FarmID: ptr.String("dq-farm-id-remove"),
	}

	mockSvc.On("DeleteQueue", mock.Anything, &deadline.DeleteQueueInput{
		FarmId:  ptr.String("dq-farm-id-remove"),
		QueueId: ptr.String("dq-id-remove"),
	}).Return(&deadline.DeleteQueueOutput{}, nil).Once()

	err := r.Remove(context.TODO())
	a.NoError(err)
	mockSvc.AssertExpectations(t)
}

func Test_Mock_DeadlineQueue_List(t *testing.T) {
	a := assert.New(t)
	parentID := "dq-parent"
	now := time.Now().UTC().Truncate(time.Second)

	mockSvc := new(mockDeadlineQueueClient)

	mockSvc.On("ListFarms", mock.Anything, mock.Anything).Return(&deadline.ListFarmsOutput{
		Farms: []deadlinetypes.FarmSummary{
			{FarmId: ptr.String(parentID)},
		},
	}, nil).Once()

	firstPage := mock.MatchedBy(func(in *deadline.ListQueuesInput) bool {
		return in.NextToken == nil && aws.ToString(in.FarmId) == parentID
	})
	secondPage := mock.MatchedBy(func(in *deadline.ListQueuesInput) bool {
		return aws.ToString(in.NextToken) == "dq-page-2" && aws.ToString(in.FarmId) == parentID
	})

	page1 := &deadline.ListQueuesOutput{
		Queues: []deadlinetypes.QueueSummary{
			{
				QueueId:     ptr.String("dq-id-0"),
				FarmId:      ptr.String("dq-farm-id-0"),
				DisplayName: ptr.String("dq-name-0"),
				Status:      "dq-status-0",
				CreatedAt:   &now,
			},
		},
		NextToken: ptr.String("dq-page-2"),
	}
	mockSvc.On("ListQueues", mock.Anything, firstPage).Return(page1, nil).Once()

	page2 := &deadline.ListQueuesOutput{
		Queues: []deadlinetypes.QueueSummary{
			{
				QueueId:     ptr.String("dq-id-1"),
				FarmId:      ptr.String("dq-farm-id-1"),
				DisplayName: ptr.String("dq-name-1"),
				Status:      "dq-status-1",
				CreatedAt:   &now,
			},
		},
	}
	mockSvc.On("ListQueues", mock.Anything, secondPage).Return(page2, nil).Once()

	lister := DeadlineQueueLister{mockSvc: mockSvc}

	resources, err := lister.List(context.TODO(), testListerOpts)
	a.NoError(err)
	a.Len(resources, 2)

	r := resources[0].(*DeadlineQueue)
	a.Equal("dq-id-0", aws.ToString(r.ID))
	a.Equal("dq-farm-id-0", aws.ToString(r.FarmID))
	a.Equal("dq-name-0", aws.ToString(r.Name))
	a.Equal("dq-status-0", r.Status)
	a.Equal(now, *r.CreatedAt)

	r = resources[1].(*DeadlineQueue)
	a.Equal("dq-id-1", aws.ToString(r.ID))
	a.Equal("dq-farm-id-1", aws.ToString(r.FarmID))
	a.Equal("dq-name-1", aws.ToString(r.Name))
	a.Equal("dq-status-1", r.Status)
	a.Equal(now, *r.CreatedAt)

	mockSvc.AssertExpectations(t)
}
