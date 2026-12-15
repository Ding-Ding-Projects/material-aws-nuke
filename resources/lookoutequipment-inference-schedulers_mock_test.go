package resources

import (
	"context"
	"errors"
	"testing"

	"github.com/gotidy/ptr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"github.com/aws/aws-sdk-go-v2/service/lookoutequipment"
	lookoutequipmenttypes "github.com/aws/aws-sdk-go-v2/service/lookoutequipment/types"
)

type mockLookoutEquipmentInferenceSchedulerClient struct {
	mock.Mock
}

func (m *mockLookoutEquipmentInferenceSchedulerClient) ListInferenceSchedulers(
	ctx context.Context, params *lookoutequipment.ListInferenceSchedulersInput, _ ...func(*lookoutequipment.Options),
) (*lookoutequipment.ListInferenceSchedulersOutput, error) {
	args := m.Called(ctx, params)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*lookoutequipment.ListInferenceSchedulersOutput), args.Error(1)
}

func (m *mockLookoutEquipmentInferenceSchedulerClient) StopInferenceScheduler(
	ctx context.Context, params *lookoutequipment.StopInferenceSchedulerInput, _ ...func(*lookoutequipment.Options),
) (*lookoutequipment.StopInferenceSchedulerOutput, error) {
	args := m.Called(ctx, params)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*lookoutequipment.StopInferenceSchedulerOutput), args.Error(1)
}

func (m *mockLookoutEquipmentInferenceSchedulerClient) DeleteInferenceScheduler(
	ctx context.Context, params *lookoutequipment.DeleteInferenceSchedulerInput, _ ...func(*lookoutequipment.Options),
) (*lookoutequipment.DeleteInferenceSchedulerOutput, error) {
	args := m.Called(ctx, params)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*lookoutequipment.DeleteInferenceSchedulerOutput), args.Error(1)
}

func Test_Mock_LookoutEquipmentInferenceScheduler_List(t *testing.T) {
	a := assert.New(t)

	mockSvc := new(mockLookoutEquipmentInferenceSchedulerClient)
	firstPage := mock.MatchedBy(func(in *lookoutequipment.ListInferenceSchedulersInput) bool {
		return in.NextToken == nil
	})
	secondPage := mock.MatchedBy(func(in *lookoutequipment.ListInferenceSchedulersInput) bool {
		return ptr.ToString(in.NextToken) == "LookoutEquipmentInferenceScheduler-page-2"
	})

	page1 := &lookoutequipment.ListInferenceSchedulersOutput{
		InferenceSchedulerSummaries: []lookoutequipmenttypes.InferenceSchedulerSummary{{
			InferenceSchedulerName: ptr.String("test-name"),
			InferenceSchedulerArn:  ptr.String("test-arn"),
			ModelName:              ptr.String("test-model-name"),
			Status:                 lookoutequipmenttypes.InferenceSchedulerStatusStopped,
		}},
		NextToken: ptr.String("LookoutEquipmentInferenceScheduler-page-2"),
	}
	page2 := &lookoutequipment.ListInferenceSchedulersOutput{
		InferenceSchedulerSummaries: []lookoutequipmenttypes.InferenceSchedulerSummary{{
			InferenceSchedulerName: ptr.String("test-name-2"),
		}},
	}

	mockSvc.On("ListInferenceSchedulers", mock.Anything, firstPage).Return(page1, nil).Once()
	mockSvc.On("ListInferenceSchedulers", mock.Anything, secondPage).Return(page2, nil).Once()

	lister := LookoutEquipmentInferenceSchedulerLister{mockSvc: mockSvc}

	resources, err := lister.List(context.TODO(), testListerOpts)
	a.Nil(err)
	a.Len(resources, 2)

	first := resources[0].(*LookoutEquipmentInferenceScheduler)
	a.Equal("test-name", *first.Name)
	a.Equal("test-arn", *first.ARN)
	a.Equal("test-model-name", *first.ModelName)
	a.Equal(string(lookoutequipmenttypes.InferenceSchedulerStatusStopped), first.Status)

	second := resources[1].(*LookoutEquipmentInferenceScheduler)
	a.Equal("test-name-2", *second.Name)
	mockSvc.AssertExpectations(t)
}

func Test_LookoutEquipmentInferenceScheduler_Properties(t *testing.T) {
	a := assert.New(t)
	resource := LookoutEquipmentInferenceScheduler{
		Name:      ptr.String("test-name"),
		ARN:       ptr.String("test-arn"),
		ModelName: ptr.String("test-model-name"),
		Status:    string(lookoutequipmenttypes.InferenceSchedulerStatusStopped),
	}

	props := resource.Properties()
	a.Equal("test-name", props.Get("Name"))
	a.Equal("test-arn", props.Get("ARN"))
	a.Equal("test-model-name", props.Get("ModelName"))
	a.Equal(string(lookoutequipmenttypes.InferenceSchedulerStatusStopped), props.Get("Status"))

	a.Equal("test-name", resource.String())
}

func Test_Mock_LookoutEquipmentInferenceScheduler_Remove(t *testing.T) {
	a := assert.New(t)

	mockSvc := new(mockLookoutEquipmentInferenceSchedulerClient)
	resource := LookoutEquipmentInferenceScheduler{svc: mockSvc, Name: ptr.String("scheduler"),
		Status: string(lookoutequipmenttypes.InferenceSchedulerStatusStopped)}

	mockSvc.On("DeleteInferenceScheduler", mock.Anything, &lookoutequipment.DeleteInferenceSchedulerInput{
		InferenceSchedulerName: ptr.String("scheduler"),
	}).Return(&lookoutequipment.DeleteInferenceSchedulerOutput{}, nil)

	a.Nil(resource.Remove(context.TODO()))
	mockSvc.AssertNotCalled(t, "StopInferenceScheduler", mock.Anything, mock.Anything)
	mockSvc.AssertExpectations(t)
}

func Test_Mock_LookoutEquipmentInferenceScheduler_Remove_Running(t *testing.T) {
	a := assert.New(t)

	mockSvc := new(mockLookoutEquipmentInferenceSchedulerClient)
	resource := LookoutEquipmentInferenceScheduler{svc: mockSvc, Name: ptr.String("scheduler"),
		Status: string(lookoutequipmenttypes.InferenceSchedulerStatusRunning)}

	mockSvc.On("StopInferenceScheduler", mock.Anything, &lookoutequipment.StopInferenceSchedulerInput{
		InferenceSchedulerName: ptr.String("scheduler"),
	}).Return(&lookoutequipment.StopInferenceSchedulerOutput{}, nil).Once()
	mockSvc.On("DeleteInferenceScheduler", mock.Anything, &lookoutequipment.DeleteInferenceSchedulerInput{
		InferenceSchedulerName: ptr.String("scheduler"),
	}).Return(nil, errors.New("ConflictException: scheduler is stopping")).Once()
	mockSvc.On("DeleteInferenceScheduler", mock.Anything, &lookoutequipment.DeleteInferenceSchedulerInput{
		InferenceSchedulerName: ptr.String("scheduler"),
	}).Return(&lookoutequipment.DeleteInferenceSchedulerOutput{}, nil).Once()

	a.NotNil(resource.Remove(context.TODO()))
	a.Equal(string(lookoutequipmenttypes.InferenceSchedulerStatusStopping), resource.Status)
	// The retry must not try to stop the scheduler a second time.
	a.Nil(resource.Remove(context.TODO()))
	mockSvc.AssertNumberOfCalls(t, "StopInferenceScheduler", 1)
	mockSvc.AssertExpectations(t)
}
