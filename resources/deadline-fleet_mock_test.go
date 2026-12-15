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

type mockDeadlineFleetClient struct {
	mock.Mock
}

func (m *mockDeadlineFleetClient) ListFarms(ctx context.Context,
	params *deadline.ListFarmsInput, _ ...func(*deadline.Options),
) (*deadline.ListFarmsOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*deadline.ListFarmsOutput), args.Error(1)
}

func (m *mockDeadlineFleetClient) ListFleets(ctx context.Context,
	params *deadline.ListFleetsInput, _ ...func(*deadline.Options),
) (*deadline.ListFleetsOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*deadline.ListFleetsOutput), args.Error(1)
}

func (m *mockDeadlineFleetClient) DeleteFleet(ctx context.Context,
	params *deadline.DeleteFleetInput, _ ...func(*deadline.Options),
) (*deadline.DeleteFleetOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*deadline.DeleteFleetOutput), args.Error(1)
}

func Test_DeadlineFleet_Properties(t *testing.T) {
	a := assert.New(t)
	now := time.Now().UTC().Truncate(time.Second)

	r := &DeadlineFleet{
		ID:        ptr.String("df2-id"),
		FarmID:    ptr.String("df2-farm-id"),
		Name:      ptr.String("df2-name"),
		Status:    "df2-status",
		CreatedAt: &now,
	}

	props := r.Properties()

	a.Equal("df2-id", props.Get("ID"))
	a.Equal("df2-farm-id", props.Get("FarmID"))
	a.Equal("df2-name", props.Get("Name"))
	a.Equal("df2-status", props.Get("Status"))
	a.Equal(now.Format(time.RFC3339), props.Get("CreatedAt"))
}

func Test_DeadlineFleet_String(t *testing.T) {
	a := assert.New(t)

	r := &DeadlineFleet{
		Name: ptr.String("df2-name-string"),
	}

	a.Equal("df2-name-string", r.String())
}

func Test_Mock_DeadlineFleet_Remove(t *testing.T) {
	a := assert.New(t)

	mockSvc := new(mockDeadlineFleetClient)

	r := &DeadlineFleet{
		svc:    mockSvc,
		ID:     ptr.String("df2-id-remove"),
		FarmID: ptr.String("df2-farm-id-remove"),
	}

	mockSvc.On("DeleteFleet", mock.Anything, &deadline.DeleteFleetInput{
		FarmId:  ptr.String("df2-farm-id-remove"),
		FleetId: ptr.String("df2-id-remove"),
	}).Return(&deadline.DeleteFleetOutput{}, nil).Once()

	err := r.Remove(context.TODO())
	a.NoError(err)
	mockSvc.AssertExpectations(t)
}

func Test_Mock_DeadlineFleet_List(t *testing.T) {
	a := assert.New(t)
	parentID := "df2-parent"
	now := time.Now().UTC().Truncate(time.Second)

	mockSvc := new(mockDeadlineFleetClient)

	mockSvc.On("ListFarms", mock.Anything, mock.Anything).Return(&deadline.ListFarmsOutput{
		Farms: []deadlinetypes.FarmSummary{
			{FarmId: ptr.String(parentID)},
		},
	}, nil).Once()

	firstPage := mock.MatchedBy(func(in *deadline.ListFleetsInput) bool {
		return in.NextToken == nil && aws.ToString(in.FarmId) == parentID
	})
	secondPage := mock.MatchedBy(func(in *deadline.ListFleetsInput) bool {
		return aws.ToString(in.NextToken) == "df2-page-2" && aws.ToString(in.FarmId) == parentID
	})

	page1 := &deadline.ListFleetsOutput{
		Fleets: []deadlinetypes.FleetSummary{
			{
				FleetId:     ptr.String("df2-id-0"),
				FarmId:      ptr.String("df2-farm-id-0"),
				DisplayName: ptr.String("df2-name-0"),
				Status:      "df2-status-0",
				CreatedAt:   &now,
			},
		},
		NextToken: ptr.String("df2-page-2"),
	}
	mockSvc.On("ListFleets", mock.Anything, firstPage).Return(page1, nil).Once()

	page2 := &deadline.ListFleetsOutput{
		Fleets: []deadlinetypes.FleetSummary{
			{
				FleetId:     ptr.String("df2-id-1"),
				FarmId:      ptr.String("df2-farm-id-1"),
				DisplayName: ptr.String("df2-name-1"),
				Status:      "df2-status-1",
				CreatedAt:   &now,
			},
		},
	}
	mockSvc.On("ListFleets", mock.Anything, secondPage).Return(page2, nil).Once()

	lister := DeadlineFleetLister{mockSvc: mockSvc}

	resources, err := lister.List(context.TODO(), testListerOpts)
	a.NoError(err)
	a.Len(resources, 2)

	r := resources[0].(*DeadlineFleet)
	a.Equal("df2-id-0", aws.ToString(r.ID))
	a.Equal("df2-farm-id-0", aws.ToString(r.FarmID))
	a.Equal("df2-name-0", aws.ToString(r.Name))
	a.Equal("df2-status-0", r.Status)
	a.Equal(now, *r.CreatedAt)

	r = resources[1].(*DeadlineFleet)
	a.Equal("df2-id-1", aws.ToString(r.ID))
	a.Equal("df2-farm-id-1", aws.ToString(r.FarmID))
	a.Equal("df2-name-1", aws.ToString(r.Name))
	a.Equal("df2-status-1", r.Status)
	a.Equal(now, *r.CreatedAt)

	mockSvc.AssertExpectations(t)
}
