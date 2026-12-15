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

type mockDeadlineLimitClient struct {
	mock.Mock
}

func (m *mockDeadlineLimitClient) ListFarms(ctx context.Context,
	params *deadline.ListFarmsInput, _ ...func(*deadline.Options),
) (*deadline.ListFarmsOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*deadline.ListFarmsOutput), args.Error(1)
}

func (m *mockDeadlineLimitClient) ListLimits(ctx context.Context,
	params *deadline.ListLimitsInput, _ ...func(*deadline.Options),
) (*deadline.ListLimitsOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*deadline.ListLimitsOutput), args.Error(1)
}

func (m *mockDeadlineLimitClient) DeleteLimit(ctx context.Context,
	params *deadline.DeleteLimitInput, _ ...func(*deadline.Options),
) (*deadline.DeleteLimitOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*deadline.DeleteLimitOutput), args.Error(1)
}

func Test_DeadlineLimit_Properties(t *testing.T) {
	a := assert.New(t)
	now := time.Now().UTC().Truncate(time.Second)

	r := &DeadlineLimit{
		ID:                    ptr.String("dl-id"),
		FarmID:                ptr.String("dl-farm-id"),
		Name:                  ptr.String("dl-name"),
		AmountRequirementName: ptr.String("dl-amount-requirement-name"),
		CreatedAt:             &now,
	}

	props := r.Properties()

	a.Equal("dl-id", props.Get("ID"))
	a.Equal("dl-farm-id", props.Get("FarmID"))
	a.Equal("dl-name", props.Get("Name"))
	a.Equal("dl-amount-requirement-name", props.Get("AmountRequirementName"))
	a.Equal(now.Format(time.RFC3339), props.Get("CreatedAt"))
}

func Test_DeadlineLimit_String(t *testing.T) {
	a := assert.New(t)

	r := &DeadlineLimit{
		Name: ptr.String("dl-name-string"),
	}

	a.Equal("dl-name-string", r.String())
}

func Test_Mock_DeadlineLimit_Remove(t *testing.T) {
	a := assert.New(t)

	mockSvc := new(mockDeadlineLimitClient)

	r := &DeadlineLimit{
		svc:    mockSvc,
		ID:     ptr.String("dl-id-remove"),
		FarmID: ptr.String("dl-farm-id-remove"),
	}

	mockSvc.On("DeleteLimit", mock.Anything, &deadline.DeleteLimitInput{
		FarmId:  ptr.String("dl-farm-id-remove"),
		LimitId: ptr.String("dl-id-remove"),
	}).Return(&deadline.DeleteLimitOutput{}, nil).Once()

	err := r.Remove(context.TODO())
	a.NoError(err)
	mockSvc.AssertExpectations(t)
}

func Test_Mock_DeadlineLimit_List(t *testing.T) {
	a := assert.New(t)
	parentID := "dl-parent"
	now := time.Now().UTC().Truncate(time.Second)

	mockSvc := new(mockDeadlineLimitClient)

	mockSvc.On("ListFarms", mock.Anything, mock.Anything).Return(&deadline.ListFarmsOutput{
		Farms: []deadlinetypes.FarmSummary{
			{FarmId: ptr.String(parentID)},
		},
	}, nil).Once()

	firstPage := mock.MatchedBy(func(in *deadline.ListLimitsInput) bool {
		return in.NextToken == nil && aws.ToString(in.FarmId) == parentID
	})
	secondPage := mock.MatchedBy(func(in *deadline.ListLimitsInput) bool {
		return aws.ToString(in.NextToken) == "dl-page-2" && aws.ToString(in.FarmId) == parentID
	})

	page1 := &deadline.ListLimitsOutput{
		Limits: []deadlinetypes.LimitSummary{
			{
				LimitId:               ptr.String("dl-id-0"),
				FarmId:                ptr.String("dl-farm-id-0"),
				DisplayName:           ptr.String("dl-name-0"),
				AmountRequirementName: ptr.String("dl-amount-requirement-name-0"),
				CreatedAt:             &now,
			},
		},
		NextToken: ptr.String("dl-page-2"),
	}
	mockSvc.On("ListLimits", mock.Anything, firstPage).Return(page1, nil).Once()

	page2 := &deadline.ListLimitsOutput{
		Limits: []deadlinetypes.LimitSummary{
			{
				LimitId:               ptr.String("dl-id-1"),
				FarmId:                ptr.String("dl-farm-id-1"),
				DisplayName:           ptr.String("dl-name-1"),
				AmountRequirementName: ptr.String("dl-amount-requirement-name-1"),
				CreatedAt:             &now,
			},
		},
	}
	mockSvc.On("ListLimits", mock.Anything, secondPage).Return(page2, nil).Once()

	lister := DeadlineLimitLister{mockSvc: mockSvc}

	resources, err := lister.List(context.TODO(), testListerOpts)
	a.NoError(err)
	a.Len(resources, 2)

	r := resources[0].(*DeadlineLimit)
	a.Equal("dl-id-0", aws.ToString(r.ID))
	a.Equal("dl-farm-id-0", aws.ToString(r.FarmID))
	a.Equal("dl-name-0", aws.ToString(r.Name))
	a.Equal("dl-amount-requirement-name-0", aws.ToString(r.AmountRequirementName))
	a.Equal(now, *r.CreatedAt)

	r = resources[1].(*DeadlineLimit)
	a.Equal("dl-id-1", aws.ToString(r.ID))
	a.Equal("dl-farm-id-1", aws.ToString(r.FarmID))
	a.Equal("dl-name-1", aws.ToString(r.Name))
	a.Equal("dl-amount-requirement-name-1", aws.ToString(r.AmountRequirementName))
	a.Equal(now, *r.CreatedAt)

	mockSvc.AssertExpectations(t)
}
