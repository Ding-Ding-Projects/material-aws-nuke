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

type mockDeadlineQueueLimitAssociationClient struct {
	mock.Mock
}

func (m *mockDeadlineQueueLimitAssociationClient) ListFarms(ctx context.Context,
	params *deadline.ListFarmsInput, _ ...func(*deadline.Options),
) (*deadline.ListFarmsOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*deadline.ListFarmsOutput), args.Error(1)
}

func (m *mockDeadlineQueueLimitAssociationClient) ListQueueLimitAssociations(ctx context.Context,
	params *deadline.ListQueueLimitAssociationsInput, _ ...func(*deadline.Options),
) (*deadline.ListQueueLimitAssociationsOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*deadline.ListQueueLimitAssociationsOutput), args.Error(1)
}

func (m *mockDeadlineQueueLimitAssociationClient) UpdateQueueLimitAssociation(ctx context.Context,
	params *deadline.UpdateQueueLimitAssociationInput, _ ...func(*deadline.Options),
) (*deadline.UpdateQueueLimitAssociationOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*deadline.UpdateQueueLimitAssociationOutput), args.Error(1)
}

func (m *mockDeadlineQueueLimitAssociationClient) DeleteQueueLimitAssociation(ctx context.Context,
	params *deadline.DeleteQueueLimitAssociationInput, _ ...func(*deadline.Options),
) (*deadline.DeleteQueueLimitAssociationOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*deadline.DeleteQueueLimitAssociationOutput), args.Error(1)
}

func Test_DeadlineQueueLimitAssociation_Properties(t *testing.T) {
	a := assert.New(t)
	now := time.Now().UTC().Truncate(time.Second)

	r := &DeadlineQueueLimitAssociation{
		FarmID:    ptr.String("dqla-farm-id"),
		QueueID:   ptr.String("dqla-queue-id"),
		LimitID:   ptr.String("dqla-limit-id"),
		Status:    "dqla-status",
		CreatedAt: &now,
	}

	props := r.Properties()

	a.Equal("dqla-farm-id", props.Get("FarmID"))
	a.Equal("dqla-queue-id", props.Get("QueueID"))
	a.Equal("dqla-limit-id", props.Get("LimitID"))
	a.Equal("dqla-status", props.Get("Status"))
	a.Equal(now.Format(time.RFC3339), props.Get("CreatedAt"))
}

func Test_DeadlineQueueLimitAssociation_String(t *testing.T) {
	a := assert.New(t)

	r := &DeadlineQueueLimitAssociation{
		QueueID: ptr.String("dqla-queue-id-string"),
		LimitID: ptr.String("dqla-limit-id-string"),
	}

	a.Equal("dqla-queue-id-string -> dqla-limit-id-string", r.String())
}

func Test_Mock_DeadlineQueueLimitAssociation_Remove_Active(t *testing.T) {
	a := assert.New(t)

	mockSvc := new(mockDeadlineQueueLimitAssociationClient)

	r := &DeadlineQueueLimitAssociation{
		svc:     mockSvc,
		FarmID:  ptr.String("farm-1"),
		QueueID: ptr.String("queue-1"),
		LimitID: ptr.String("limitID-1"),
		Status:  string(deadlinetypes.QueueLimitAssociationStatusActive),
	}

	mockSvc.On("UpdateQueueLimitAssociation", mock.Anything, &deadline.UpdateQueueLimitAssociationInput{
		FarmId:  ptr.String("farm-1"),
		QueueId: ptr.String("queue-1"),
		LimitId: ptr.String("limitID-1"),
		Status:  deadlinetypes.UpdateQueueLimitAssociationStatusStopLimitUsageAndCancelTasks,
	}).Return(&deadline.UpdateQueueLimitAssociationOutput{}, nil).Once()

	mockSvc.On("DeleteQueueLimitAssociation", mock.Anything, &deadline.DeleteQueueLimitAssociationInput{
		FarmId:  ptr.String("farm-1"),
		QueueId: ptr.String("queue-1"),
		LimitId: ptr.String("limitID-1"),
	}).Return(&deadline.DeleteQueueLimitAssociationOutput{}, nil).Once()

	err := r.Remove(context.TODO())
	a.NoError(err)
	a.Equal(string(deadlinetypes.QueueLimitAssociationStatusStopLimitUsageAndCancelTasks), r.Status)
	mockSvc.AssertExpectations(t)
}

func Test_Mock_DeadlineQueueLimitAssociation_Remove_Stopped(t *testing.T) {
	a := assert.New(t)

	mockSvc := new(mockDeadlineQueueLimitAssociationClient)

	r := &DeadlineQueueLimitAssociation{
		svc:     mockSvc,
		FarmID:  ptr.String("farm-1"),
		QueueID: ptr.String("queue-1"),
		LimitID: ptr.String("limitID-1"),
		Status:  string(deadlinetypes.QueueLimitAssociationStatusStopped),
	}

	mockSvc.On("DeleteQueueLimitAssociation", mock.Anything, &deadline.DeleteQueueLimitAssociationInput{
		FarmId:  ptr.String("farm-1"),
		QueueId: ptr.String("queue-1"),
		LimitId: ptr.String("limitID-1"),
	}).Return(&deadline.DeleteQueueLimitAssociationOutput{}, nil).Once()

	err := r.Remove(context.TODO())
	a.NoError(err)
	mockSvc.AssertNotCalled(t, "UpdateQueueLimitAssociation", mock.Anything, mock.Anything)
	mockSvc.AssertExpectations(t)
}

func Test_Mock_DeadlineQueueLimitAssociation_List(t *testing.T) {
	a := assert.New(t)
	parentID := "dqla-parent"
	now := time.Now().UTC().Truncate(time.Second)

	mockSvc := new(mockDeadlineQueueLimitAssociationClient)

	mockSvc.On("ListFarms", mock.Anything, mock.Anything).Return(&deadline.ListFarmsOutput{
		Farms: []deadlinetypes.FarmSummary{
			{FarmId: ptr.String(parentID)},
		},
	}, nil).Once()

	firstPage := mock.MatchedBy(func(in *deadline.ListQueueLimitAssociationsInput) bool {
		return in.NextToken == nil && aws.ToString(in.FarmId) == parentID
	})
	secondPage := mock.MatchedBy(func(in *deadline.ListQueueLimitAssociationsInput) bool {
		return aws.ToString(in.NextToken) == "dqla-page-2" && aws.ToString(in.FarmId) == parentID
	})

	page1 := &deadline.ListQueueLimitAssociationsOutput{
		QueueLimitAssociations: []deadlinetypes.QueueLimitAssociationSummary{
			{
				QueueId:   ptr.String("dqla-queue-id-0"),
				LimitId:   ptr.String("dqla-limit-id-0"),
				Status:    "dqla-status-0",
				CreatedAt: &now,
			},
		},
		NextToken: ptr.String("dqla-page-2"),
	}
	mockSvc.On("ListQueueLimitAssociations", mock.Anything, firstPage).Return(page1, nil).Once()

	page2 := &deadline.ListQueueLimitAssociationsOutput{
		QueueLimitAssociations: []deadlinetypes.QueueLimitAssociationSummary{
			{
				QueueId:   ptr.String("dqla-queue-id-1"),
				LimitId:   ptr.String("dqla-limit-id-1"),
				Status:    "dqla-status-1",
				CreatedAt: &now,
			},
		},
	}
	mockSvc.On("ListQueueLimitAssociations", mock.Anything, secondPage).Return(page2, nil).Once()

	lister := DeadlineQueueLimitAssociationLister{mockSvc: mockSvc}

	resources, err := lister.List(context.TODO(), testListerOpts)
	a.NoError(err)
	a.Len(resources, 2)

	r := resources[0].(*DeadlineQueueLimitAssociation)
	a.Equal("dqla-queue-id-0", aws.ToString(r.QueueID))
	a.Equal("dqla-limit-id-0", aws.ToString(r.LimitID))
	a.Equal("dqla-status-0", r.Status)
	a.Equal(now, *r.CreatedAt)
	a.Equal(parentID, aws.ToString(r.FarmID))

	r = resources[1].(*DeadlineQueueLimitAssociation)
	a.Equal("dqla-queue-id-1", aws.ToString(r.QueueID))
	a.Equal("dqla-limit-id-1", aws.ToString(r.LimitID))
	a.Equal("dqla-status-1", r.Status)
	a.Equal(now, *r.CreatedAt)
	a.Equal(parentID, aws.ToString(r.FarmID))

	mockSvc.AssertExpectations(t)
}
