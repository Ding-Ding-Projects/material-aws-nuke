package resources

import (
	"context"
	"testing"

	"github.com/gotidy/ptr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"github.com/aws/aws-sdk-go-v2/service/lookoutequipment"
	lookoutequipmenttypes "github.com/aws/aws-sdk-go-v2/service/lookoutequipment/types"
)

type mockLookoutEquipmentRetrainingSchedulerClient struct {
	mock.Mock
}

func (m *mockLookoutEquipmentRetrainingSchedulerClient) ListRetrainingSchedulers(
	ctx context.Context, params *lookoutequipment.ListRetrainingSchedulersInput, _ ...func(*lookoutequipment.Options),
) (*lookoutequipment.ListRetrainingSchedulersOutput, error) {
	args := m.Called(ctx, params)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*lookoutequipment.ListRetrainingSchedulersOutput), args.Error(1)
}

func (m *mockLookoutEquipmentRetrainingSchedulerClient) StopRetrainingScheduler(
	ctx context.Context, params *lookoutequipment.StopRetrainingSchedulerInput, _ ...func(*lookoutequipment.Options),
) (*lookoutequipment.StopRetrainingSchedulerOutput, error) {
	args := m.Called(ctx, params)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*lookoutequipment.StopRetrainingSchedulerOutput), args.Error(1)
}

func (m *mockLookoutEquipmentRetrainingSchedulerClient) DeleteRetrainingScheduler(
	ctx context.Context, params *lookoutequipment.DeleteRetrainingSchedulerInput, _ ...func(*lookoutequipment.Options),
) (*lookoutequipment.DeleteRetrainingSchedulerOutput, error) {
	args := m.Called(ctx, params)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*lookoutequipment.DeleteRetrainingSchedulerOutput), args.Error(1)
}

func Test_Mock_LookoutEquipmentRetrainingScheduler_List(t *testing.T) {
	a := assert.New(t)

	mockSvc := new(mockLookoutEquipmentRetrainingSchedulerClient)
	firstPage := mock.MatchedBy(func(in *lookoutequipment.ListRetrainingSchedulersInput) bool {
		return in.NextToken == nil
	})
	secondPage := mock.MatchedBy(func(in *lookoutequipment.ListRetrainingSchedulersInput) bool {
		return ptr.ToString(in.NextToken) == "LookoutEquipmentRetrainingScheduler-page-2"
	})

	page1 := &lookoutequipment.ListRetrainingSchedulersOutput{
		RetrainingSchedulerSummaries: []lookoutequipmenttypes.RetrainingSchedulerSummary{{
			ModelName:           ptr.String("test-model-name"),
			ModelArn:            ptr.String("test-model-arn"),
			Status:              lookoutequipmenttypes.RetrainingSchedulerStatusStopped,
			RetrainingFrequency: ptr.String("P30D"),
			LookbackWindow:      ptr.String("P360D"),
		}},
		NextToken: ptr.String("LookoutEquipmentRetrainingScheduler-page-2"),
	}
	page2 := &lookoutequipment.ListRetrainingSchedulersOutput{
		RetrainingSchedulerSummaries: []lookoutequipmenttypes.RetrainingSchedulerSummary{{
			ModelName: ptr.String("test-model-name-2"),
		}},
	}

	mockSvc.On("ListRetrainingSchedulers", mock.Anything, firstPage).Return(page1, nil).Once()
	mockSvc.On("ListRetrainingSchedulers", mock.Anything, secondPage).Return(page2, nil).Once()

	lister := LookoutEquipmentRetrainingSchedulerLister{mockSvc: mockSvc}

	resources, err := lister.List(context.TODO(), testListerOpts)
	a.Nil(err)
	a.Len(resources, 2)

	first := resources[0].(*LookoutEquipmentRetrainingScheduler)
	a.Equal("test-model-name", *first.ModelName)
	a.Equal("test-model-arn", *first.ModelARN)
	a.Equal(string(lookoutequipmenttypes.RetrainingSchedulerStatusStopped), first.Status)
	a.Equal("P30D", *first.RetrainingFrequency)
	a.Equal("P360D", *first.LookbackWindow)

	second := resources[1].(*LookoutEquipmentRetrainingScheduler)
	a.Equal("test-model-name-2", *second.ModelName)
	mockSvc.AssertExpectations(t)
}

func Test_LookoutEquipmentRetrainingScheduler_Properties(t *testing.T) {
	a := assert.New(t)
	resource := LookoutEquipmentRetrainingScheduler{
		ModelName:           ptr.String("test-model-name"),
		ModelARN:            ptr.String("test-model-arn"),
		Status:              string(lookoutequipmenttypes.RetrainingSchedulerStatusStopped),
		RetrainingFrequency: ptr.String("P30D"),
		LookbackWindow:      ptr.String("P360D"),
	}

	props := resource.Properties()
	a.Equal("test-model-name", props.Get("ModelName"))
	a.Equal("test-model-arn", props.Get("ModelARN"))
	a.Equal(string(lookoutequipmenttypes.RetrainingSchedulerStatusStopped), props.Get("Status"))
	a.Equal("P30D", props.Get("RetrainingFrequency"))
	a.Equal("P360D", props.Get("LookbackWindow"))

	a.Equal("test-model-name", resource.String())
}

func Test_Mock_LookoutEquipmentRetrainingScheduler_Remove(t *testing.T) {
	a := assert.New(t)

	mockSvc := new(mockLookoutEquipmentRetrainingSchedulerClient)
	resource := LookoutEquipmentRetrainingScheduler{svc: mockSvc, ModelName: ptr.String("model"),
		Status: string(lookoutequipmenttypes.RetrainingSchedulerStatusStopped)}

	mockSvc.On("DeleteRetrainingScheduler", mock.Anything, &lookoutequipment.DeleteRetrainingSchedulerInput{
		ModelName: ptr.String("model"),
	}).Return(&lookoutequipment.DeleteRetrainingSchedulerOutput{}, nil)

	a.Nil(resource.Remove(context.TODO()))
	mockSvc.AssertNotCalled(t, "StopRetrainingScheduler", mock.Anything, mock.Anything)
	mockSvc.AssertExpectations(t)
}

func Test_Mock_LookoutEquipmentRetrainingScheduler_Remove_Running(t *testing.T) {
	a := assert.New(t)

	mockSvc := new(mockLookoutEquipmentRetrainingSchedulerClient)
	resource := LookoutEquipmentRetrainingScheduler{svc: mockSvc, ModelName: ptr.String("model"),
		Status: string(lookoutequipmenttypes.RetrainingSchedulerStatusRunning)}

	mockSvc.On("StopRetrainingScheduler", mock.Anything, &lookoutequipment.StopRetrainingSchedulerInput{
		ModelName: ptr.String("model"),
	}).Return(&lookoutequipment.StopRetrainingSchedulerOutput{}, nil).Once()
	mockSvc.On("DeleteRetrainingScheduler", mock.Anything, &lookoutequipment.DeleteRetrainingSchedulerInput{
		ModelName: ptr.String("model"),
	}).Return(&lookoutequipment.DeleteRetrainingSchedulerOutput{}, nil)

	a.Nil(resource.Remove(context.TODO()))
	a.Equal(string(lookoutequipmenttypes.RetrainingSchedulerStatusStopping), resource.Status)
	mockSvc.AssertExpectations(t)
}
