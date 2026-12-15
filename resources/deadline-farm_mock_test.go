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

type mockDeadlineFarmClient struct {
	mock.Mock
}

func (m *mockDeadlineFarmClient) ListFarms(ctx context.Context,
	params *deadline.ListFarmsInput, _ ...func(*deadline.Options),
) (*deadline.ListFarmsOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*deadline.ListFarmsOutput), args.Error(1)
}

func (m *mockDeadlineFarmClient) DeleteFarm(ctx context.Context,
	params *deadline.DeleteFarmInput, _ ...func(*deadline.Options),
) (*deadline.DeleteFarmOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*deadline.DeleteFarmOutput), args.Error(1)
}

func Test_DeadlineFarm_Properties(t *testing.T) {
	a := assert.New(t)
	now := time.Now().UTC().Truncate(time.Second)

	r := &DeadlineFarm{
		ID:        ptr.String("df-id"),
		Name:      ptr.String("df-name"),
		CreatedAt: &now,
	}

	props := r.Properties()

	a.Equal("df-id", props.Get("ID"))
	a.Equal("df-name", props.Get("Name"))
	a.Equal(now.Format(time.RFC3339), props.Get("CreatedAt"))
}

func Test_DeadlineFarm_String(t *testing.T) {
	a := assert.New(t)

	r := &DeadlineFarm{
		Name: ptr.String("df-name-string"),
	}

	a.Equal("df-name-string", r.String())
}

func Test_Mock_DeadlineFarm_Remove(t *testing.T) {
	a := assert.New(t)

	mockSvc := new(mockDeadlineFarmClient)

	r := &DeadlineFarm{
		svc: mockSvc,
		ID:  ptr.String("df-id-remove"),
	}

	mockSvc.On("DeleteFarm", mock.Anything, &deadline.DeleteFarmInput{
		FarmId: ptr.String("df-id-remove"),
	}).Return(&deadline.DeleteFarmOutput{}, nil).Once()

	err := r.Remove(context.TODO())
	a.NoError(err)
	mockSvc.AssertExpectations(t)
}

func Test_Mock_DeadlineFarm_List(t *testing.T) {
	a := assert.New(t)
	now := time.Now().UTC().Truncate(time.Second)

	mockSvc := new(mockDeadlineFarmClient)

	firstPage := mock.MatchedBy(func(in *deadline.ListFarmsInput) bool {
		return in.NextToken == nil
	})
	secondPage := mock.MatchedBy(func(in *deadline.ListFarmsInput) bool {
		return aws.ToString(in.NextToken) == "df-page-2"
	})

	page1 := &deadline.ListFarmsOutput{
		Farms: []deadlinetypes.FarmSummary{
			{
				FarmId:      ptr.String("df-id-0"),
				DisplayName: ptr.String("df-name-0"),
				CreatedAt:   &now,
			},
		},
		NextToken: ptr.String("df-page-2"),
	}
	mockSvc.On("ListFarms", mock.Anything, firstPage).Return(page1, nil).Once()

	page2 := &deadline.ListFarmsOutput{
		Farms: []deadlinetypes.FarmSummary{
			{
				FarmId:      ptr.String("df-id-1"),
				DisplayName: ptr.String("df-name-1"),
				CreatedAt:   &now,
			},
		},
	}
	mockSvc.On("ListFarms", mock.Anything, secondPage).Return(page2, nil).Once()

	lister := DeadlineFarmLister{mockSvc: mockSvc}

	resources, err := lister.List(context.TODO(), testListerOpts)
	a.NoError(err)
	a.Len(resources, 2)

	r := resources[0].(*DeadlineFarm)
	a.Equal("df-id-0", aws.ToString(r.ID))
	a.Equal("df-name-0", aws.ToString(r.Name))
	a.Equal(now, *r.CreatedAt)

	r = resources[1].(*DeadlineFarm)
	a.Equal("df-id-1", aws.ToString(r.ID))
	a.Equal("df-name-1", aws.ToString(r.Name))
	a.Equal(now, *r.CreatedAt)

	mockSvc.AssertExpectations(t)
}
