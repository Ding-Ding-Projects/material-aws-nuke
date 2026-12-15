package resources

import (
	"context"
	"testing"

	"github.com/gotidy/ptr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/drs"
	drstypes "github.com/aws/aws-sdk-go-v2/service/drs/types"
)

type mockDRSRecoveryPlanClient struct {
	mock.Mock
}

func (m *mockDRSRecoveryPlanClient) ListRecoveryPlans(ctx context.Context,
	params *drs.ListRecoveryPlansInput, _ ...func(*drs.Options),
) (*drs.ListRecoveryPlansOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*drs.ListRecoveryPlansOutput), args.Error(1)
}

func (m *mockDRSRecoveryPlanClient) ListTagsForResource(ctx context.Context,
	params *drs.ListTagsForResourceInput, _ ...func(*drs.Options),
) (*drs.ListTagsForResourceOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*drs.ListTagsForResourceOutput), args.Error(1)
}

func (m *mockDRSRecoveryPlanClient) DeleteRecoveryPlan(ctx context.Context,
	params *drs.DeleteRecoveryPlanInput, _ ...func(*drs.Options),
) (*drs.DeleteRecoveryPlanOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*drs.DeleteRecoveryPlanOutput), args.Error(1)
}

func Test_DRSRecoveryPlan_Properties(t *testing.T) {
	a := assert.New(t)

	r := &DRSRecoveryPlan{
		ARN:       ptr.String("drp-arn"),
		Name:      ptr.String("drp-name"),
		Status:    "drp-status",
		CreatedAt: ptr.String("drp-created-at"),
		Tags:      map[string]string{"drp-tag": "drp-tag-value"},
	}

	props := r.Properties()

	a.Equal("drp-arn", props.Get("ARN"))
	a.Equal("drp-name", props.Get("Name"))
	a.Equal("drp-status", props.Get("Status"))
	a.Equal("drp-created-at", props.Get("CreatedAt"))
	a.Equal("drp-tag-value", props.Get("tag:drp-tag"))
}

func Test_DRSRecoveryPlan_String(t *testing.T) {
	a := assert.New(t)

	r := &DRSRecoveryPlan{
		Name: ptr.String("drp-name-string"),
	}

	a.Equal("drp-name-string", r.String())
}

func Test_Mock_DRSRecoveryPlan_Remove(t *testing.T) {
	a := assert.New(t)

	mockSvc := new(mockDRSRecoveryPlanClient)

	r := &DRSRecoveryPlan{
		svc: mockSvc,
		ARN: ptr.String("drp-arn-remove"),
	}

	mockSvc.On("DeleteRecoveryPlan", mock.Anything, &drs.DeleteRecoveryPlanInput{
		RecoveryPlanArn: ptr.String("drp-arn-remove"),
	}).Return(&drs.DeleteRecoveryPlanOutput{}, nil).Once()

	err := r.Remove(context.TODO())
	a.NoError(err)
	mockSvc.AssertExpectations(t)
}

func Test_Mock_DRSRecoveryPlan_List(t *testing.T) {
	a := assert.New(t)
	tagKey := "drp-tag"
	tagValue := "drp-tag-value"

	mockSvc := new(mockDRSRecoveryPlanClient)

	firstPage := mock.MatchedBy(func(in *drs.ListRecoveryPlansInput) bool {
		return in.NextToken == nil
	})
	secondPage := mock.MatchedBy(func(in *drs.ListRecoveryPlansInput) bool {
		return aws.ToString(in.NextToken) == "drp-page-2"
	})

	page1 := &drs.ListRecoveryPlansOutput{
		RecoveryPlans: []drstypes.RecoveryPlanSummary{
			{
				RecoveryPlanArn: ptr.String("drp-arn-0"),
				Name:            ptr.String("drp-name-0"),
				Status:          "drp-status-0",
				CreatedAt:       ptr.String("drp-created-at-0"),
			},
		},
		NextToken: ptr.String("drp-page-2"),
	}
	mockSvc.On("ListRecoveryPlans", mock.Anything, firstPage).Return(page1, nil).Once()

	page2 := &drs.ListRecoveryPlansOutput{
		RecoveryPlans: []drstypes.RecoveryPlanSummary{
			{
				RecoveryPlanArn: ptr.String("drp-arn-1"),
				Name:            ptr.String("drp-name-1"),
				Status:          "drp-status-1",
				CreatedAt:       ptr.String("drp-created-at-1"),
			},
		},
	}
	mockSvc.On("ListRecoveryPlans", mock.Anything, secondPage).Return(page2, nil).Once()

	mockSvc.On("ListTagsForResource", mock.Anything, mock.Anything).Return(&drs.ListTagsForResourceOutput{
		Tags: map[string]string{tagKey: tagValue},
	}, nil)

	lister := DRSRecoveryPlanLister{mockSvc: mockSvc}

	resources, err := lister.List(context.TODO(), testListerOpts)
	a.NoError(err)
	a.Len(resources, 2)

	r := resources[0].(*DRSRecoveryPlan)
	a.Equal("drp-arn-0", aws.ToString(r.ARN))
	a.Equal("drp-name-0", aws.ToString(r.Name))
	a.Equal("drp-status-0", r.Status)
	a.Equal("drp-created-at-0", aws.ToString(r.CreatedAt))
	a.Equal(tagValue, r.Tags[tagKey])

	r = resources[1].(*DRSRecoveryPlan)
	a.Equal("drp-arn-1", aws.ToString(r.ARN))
	a.Equal("drp-name-1", aws.ToString(r.Name))
	a.Equal("drp-status-1", r.Status)
	a.Equal("drp-created-at-1", aws.ToString(r.CreatedAt))
	a.Equal(tagValue, r.Tags[tagKey])

	mockSvc.AssertExpectations(t)
}

func Test_Mock_DRSRecoveryPlan_List_NotInitialized(t *testing.T) {
	a := assert.New(t)

	mockSvc := new(mockDRSRecoveryPlanClient)

	notInitialized := &drstypes.UninitializedAccountException{Message: ptr.String("not initialized")}
	mockSvc.On("ListRecoveryPlans", mock.Anything, mock.Anything).Return(
		(*drs.ListRecoveryPlansOutput)(nil), notInitialized).Once()

	lister := DRSRecoveryPlanLister{mockSvc: mockSvc}

	resources, err := lister.List(context.TODO(), testListerOpts)
	a.NoError(err)
	a.Empty(resources)
	mockSvc.AssertExpectations(t)
}
