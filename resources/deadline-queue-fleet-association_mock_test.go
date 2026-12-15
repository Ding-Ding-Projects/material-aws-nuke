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

type mockDeadlineQueueFleetAssociationClient struct {
	mock.Mock
}

func (m *mockDeadlineQueueFleetAssociationClient) ListFarms(ctx context.Context,
	params *deadline.ListFarmsInput, _ ...func(*deadline.Options),
) (*deadline.ListFarmsOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*deadline.ListFarmsOutput), args.Error(1)
}

func (m *mockDeadlineQueueFleetAssociationClient) ListQueueFleetAssociations(ctx context.Context,
	params *deadline.ListQueueFleetAssociationsInput, _ ...func(*deadline.Options),
) (*deadline.ListQueueFleetAssociationsOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*deadline.ListQueueFleetAssociationsOutput), args.Error(1)
}

func (m *mockDeadlineQueueFleetAssociationClient) UpdateQueueFleetAssociation(ctx context.Context,
	params *deadline.UpdateQueueFleetAssociationInput, _ ...func(*deadline.Options),
) (*deadline.UpdateQueueFleetAssociationOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*deadline.UpdateQueueFleetAssociationOutput), args.Error(1)
}

func (m *mockDeadlineQueueFleetAssociationClient) DeleteQueueFleetAssociation(ctx context.Context,
	params *deadline.DeleteQueueFleetAssociationInput, _ ...func(*deadline.Options),
) (*deadline.DeleteQueueFleetAssociationOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*deadline.DeleteQueueFleetAssociationOutput), args.Error(1)
}

func Test_DeadlineQueueFleetAssociation_Properties(t *testing.T) {
	a := assert.New(t)
	now := time.Now().UTC().Truncate(time.Second)

	r := &DeadlineQueueFleetAssociation{
		FarmID:    ptr.String("dqfa-farm-id"),
		QueueID:   ptr.String("dqfa-queue-id"),
		FleetID:   ptr.String("dqfa-fleet-id"),
		Status:    "dqfa-status",
		CreatedAt: &now,
	}

	props := r.Properties()

	a.Equal("dqfa-farm-id", props.Get("FarmID"))
	a.Equal("dqfa-queue-id", props.Get("QueueID"))
	a.Equal("dqfa-fleet-id", props.Get("FleetID"))
	a.Equal("dqfa-status", props.Get("Status"))
	a.Equal(now.Format(time.RFC3339), props.Get("CreatedAt"))
}

func Test_DeadlineQueueFleetAssociation_String(t *testing.T) {
	a := assert.New(t)

	r := &DeadlineQueueFleetAssociation{
		QueueID: ptr.String("dqfa-queue-id-string"),
		FleetID: ptr.String("dqfa-fleet-id-string"),
	}

	a.Equal("dqfa-queue-id-string -> dqfa-fleet-id-string", r.String())
}

func Test_Mock_DeadlineQueueFleetAssociation_Remove_Active(t *testing.T) {
	a := assert.New(t)

	mockSvc := new(mockDeadlineQueueFleetAssociationClient)

	r := &DeadlineQueueFleetAssociation{
		svc:     mockSvc,
		FarmID:  ptr.String("farm-1"),
		QueueID: ptr.String("queue-1"),
		FleetID: ptr.String("fleetID-1"),
		Status:  string(deadlinetypes.QueueFleetAssociationStatusActive),
	}

	mockSvc.On("UpdateQueueFleetAssociation", mock.Anything, &deadline.UpdateQueueFleetAssociationInput{
		FarmId:  ptr.String("farm-1"),
		QueueId: ptr.String("queue-1"),
		FleetId: ptr.String("fleetID-1"),
		Status:  deadlinetypes.UpdateQueueFleetAssociationStatusStopSchedulingAndCancelTasks,
	}).Return(&deadline.UpdateQueueFleetAssociationOutput{}, nil).Once()

	mockSvc.On("DeleteQueueFleetAssociation", mock.Anything, &deadline.DeleteQueueFleetAssociationInput{
		FarmId:  ptr.String("farm-1"),
		QueueId: ptr.String("queue-1"),
		FleetId: ptr.String("fleetID-1"),
	}).Return(&deadline.DeleteQueueFleetAssociationOutput{}, nil).Once()

	err := r.Remove(context.TODO())
	a.NoError(err)
	a.Equal(string(deadlinetypes.QueueFleetAssociationStatusStopSchedulingAndCancelTasks), r.Status)
	mockSvc.AssertExpectations(t)
}

func Test_Mock_DeadlineQueueFleetAssociation_Remove_Stopped(t *testing.T) {
	a := assert.New(t)

	mockSvc := new(mockDeadlineQueueFleetAssociationClient)

	r := &DeadlineQueueFleetAssociation{
		svc:     mockSvc,
		FarmID:  ptr.String("farm-1"),
		QueueID: ptr.String("queue-1"),
		FleetID: ptr.String("fleetID-1"),
		Status:  string(deadlinetypes.QueueFleetAssociationStatusStopped),
	}

	mockSvc.On("DeleteQueueFleetAssociation", mock.Anything, &deadline.DeleteQueueFleetAssociationInput{
		FarmId:  ptr.String("farm-1"),
		QueueId: ptr.String("queue-1"),
		FleetId: ptr.String("fleetID-1"),
	}).Return(&deadline.DeleteQueueFleetAssociationOutput{}, nil).Once()

	err := r.Remove(context.TODO())
	a.NoError(err)
	mockSvc.AssertNotCalled(t, "UpdateQueueFleetAssociation", mock.Anything, mock.Anything)
	mockSvc.AssertExpectations(t)
}

func Test_Mock_DeadlineQueueFleetAssociation_List(t *testing.T) {
	a := assert.New(t)
	parentID := "dqfa-parent"
	now := time.Now().UTC().Truncate(time.Second)

	mockSvc := new(mockDeadlineQueueFleetAssociationClient)

	mockSvc.On("ListFarms", mock.Anything, mock.Anything).Return(&deadline.ListFarmsOutput{
		Farms: []deadlinetypes.FarmSummary{
			{FarmId: ptr.String(parentID)},
		},
	}, nil).Once()

	firstPage := mock.MatchedBy(func(in *deadline.ListQueueFleetAssociationsInput) bool {
		return in.NextToken == nil && aws.ToString(in.FarmId) == parentID
	})
	secondPage := mock.MatchedBy(func(in *deadline.ListQueueFleetAssociationsInput) bool {
		return aws.ToString(in.NextToken) == "dqfa-page-2" && aws.ToString(in.FarmId) == parentID
	})

	page1 := &deadline.ListQueueFleetAssociationsOutput{
		QueueFleetAssociations: []deadlinetypes.QueueFleetAssociationSummary{
			{
				QueueId:   ptr.String("dqfa-queue-id-0"),
				FleetId:   ptr.String("dqfa-fleet-id-0"),
				Status:    "dqfa-status-0",
				CreatedAt: &now,
			},
		},
		NextToken: ptr.String("dqfa-page-2"),
	}
	mockSvc.On("ListQueueFleetAssociations", mock.Anything, firstPage).Return(page1, nil).Once()

	page2 := &deadline.ListQueueFleetAssociationsOutput{
		QueueFleetAssociations: []deadlinetypes.QueueFleetAssociationSummary{
			{
				QueueId:   ptr.String("dqfa-queue-id-1"),
				FleetId:   ptr.String("dqfa-fleet-id-1"),
				Status:    "dqfa-status-1",
				CreatedAt: &now,
			},
		},
	}
	mockSvc.On("ListQueueFleetAssociations", mock.Anything, secondPage).Return(page2, nil).Once()

	lister := DeadlineQueueFleetAssociationLister{mockSvc: mockSvc}

	resources, err := lister.List(context.TODO(), testListerOpts)
	a.NoError(err)
	a.Len(resources, 2)

	r := resources[0].(*DeadlineQueueFleetAssociation)
	a.Equal("dqfa-queue-id-0", aws.ToString(r.QueueID))
	a.Equal("dqfa-fleet-id-0", aws.ToString(r.FleetID))
	a.Equal("dqfa-status-0", r.Status)
	a.Equal(now, *r.CreatedAt)
	a.Equal(parentID, aws.ToString(r.FarmID))

	r = resources[1].(*DeadlineQueueFleetAssociation)
	a.Equal("dqfa-queue-id-1", aws.ToString(r.QueueID))
	a.Equal("dqfa-fleet-id-1", aws.ToString(r.FleetID))
	a.Equal("dqfa-status-1", r.Status)
	a.Equal(now, *r.CreatedAt)
	a.Equal(parentID, aws.ToString(r.FarmID))

	mockSvc.AssertExpectations(t)
}
