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

type mockDeadlineBudgetClient struct {
	mock.Mock
}

func (m *mockDeadlineBudgetClient) ListFarms(ctx context.Context,
	params *deadline.ListFarmsInput, _ ...func(*deadline.Options),
) (*deadline.ListFarmsOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*deadline.ListFarmsOutput), args.Error(1)
}

func (m *mockDeadlineBudgetClient) ListBudgets(ctx context.Context,
	params *deadline.ListBudgetsInput, _ ...func(*deadline.Options),
) (*deadline.ListBudgetsOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*deadline.ListBudgetsOutput), args.Error(1)
}

func (m *mockDeadlineBudgetClient) DeleteBudget(ctx context.Context,
	params *deadline.DeleteBudgetInput, _ ...func(*deadline.Options),
) (*deadline.DeleteBudgetOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*deadline.DeleteBudgetOutput), args.Error(1)
}

func Test_DeadlineBudget_Properties(t *testing.T) {
	a := assert.New(t)
	now := time.Now().UTC().Truncate(time.Second)

	r := &DeadlineBudget{
		ID:        ptr.String("db-id"),
		FarmID:    ptr.String("db-farm-id"),
		Name:      ptr.String("db-name"),
		Status:    "db-status",
		CreatedAt: &now,
	}

	props := r.Properties()

	a.Equal("db-id", props.Get("ID"))
	a.Equal("db-farm-id", props.Get("FarmID"))
	a.Equal("db-name", props.Get("Name"))
	a.Equal("db-status", props.Get("Status"))
	a.Equal(now.Format(time.RFC3339), props.Get("CreatedAt"))
}

func Test_DeadlineBudget_String(t *testing.T) {
	a := assert.New(t)

	r := &DeadlineBudget{
		Name: ptr.String("db-name-string"),
	}

	a.Equal("db-name-string", r.String())
}

func Test_Mock_DeadlineBudget_Remove(t *testing.T) {
	a := assert.New(t)

	mockSvc := new(mockDeadlineBudgetClient)

	r := &DeadlineBudget{
		svc:    mockSvc,
		ID:     ptr.String("db-id-remove"),
		FarmID: ptr.String("db-farm-id-remove"),
	}

	mockSvc.On("DeleteBudget", mock.Anything, &deadline.DeleteBudgetInput{
		BudgetId: ptr.String("db-id-remove"),
		FarmId:   ptr.String("db-farm-id-remove"),
	}).Return(&deadline.DeleteBudgetOutput{}, nil).Once()

	err := r.Remove(context.TODO())
	a.NoError(err)
	mockSvc.AssertExpectations(t)
}

func Test_Mock_DeadlineBudget_List(t *testing.T) {
	a := assert.New(t)
	parentID := "db-parent"
	now := time.Now().UTC().Truncate(time.Second)

	mockSvc := new(mockDeadlineBudgetClient)

	mockSvc.On("ListFarms", mock.Anything, mock.Anything).Return(&deadline.ListFarmsOutput{
		Farms: []deadlinetypes.FarmSummary{
			{FarmId: ptr.String(parentID)},
		},
	}, nil).Once()

	firstPage := mock.MatchedBy(func(in *deadline.ListBudgetsInput) bool {
		return in.NextToken == nil && aws.ToString(in.FarmId) == parentID
	})
	secondPage := mock.MatchedBy(func(in *deadline.ListBudgetsInput) bool {
		return aws.ToString(in.NextToken) == "db-page-2" && aws.ToString(in.FarmId) == parentID
	})

	page1 := &deadline.ListBudgetsOutput{
		Budgets: []deadlinetypes.BudgetSummary{
			{
				BudgetId:    ptr.String("db-id-0"),
				DisplayName: ptr.String("db-name-0"),
				Status:      "db-status-0",
				CreatedAt:   &now,
			},
		},
		NextToken: ptr.String("db-page-2"),
	}
	mockSvc.On("ListBudgets", mock.Anything, firstPage).Return(page1, nil).Once()

	page2 := &deadline.ListBudgetsOutput{
		Budgets: []deadlinetypes.BudgetSummary{
			{
				BudgetId:    ptr.String("db-id-1"),
				DisplayName: ptr.String("db-name-1"),
				Status:      "db-status-1",
				CreatedAt:   &now,
			},
		},
	}
	mockSvc.On("ListBudgets", mock.Anything, secondPage).Return(page2, nil).Once()

	lister := DeadlineBudgetLister{mockSvc: mockSvc}

	resources, err := lister.List(context.TODO(), testListerOpts)
	a.NoError(err)
	a.Len(resources, 2)

	r := resources[0].(*DeadlineBudget)
	a.Equal("db-id-0", aws.ToString(r.ID))
	a.Equal("db-name-0", aws.ToString(r.Name))
	a.Equal("db-status-0", r.Status)
	a.Equal(now, *r.CreatedAt)
	a.Equal(parentID, aws.ToString(r.FarmID))

	r = resources[1].(*DeadlineBudget)
	a.Equal("db-id-1", aws.ToString(r.ID))
	a.Equal("db-name-1", aws.ToString(r.Name))
	a.Equal("db-status-1", r.Status)
	a.Equal(now, *r.CreatedAt)
	a.Equal(parentID, aws.ToString(r.FarmID))

	mockSvc.AssertExpectations(t)
}
