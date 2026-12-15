package resources

import (
	"context"
	"testing"
	"time"

	"github.com/gotidy/ptr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"github.com/aws/aws-sdk-go-v2/service/lookoutequipment"
	lookoutequipmenttypes "github.com/aws/aws-sdk-go-v2/service/lookoutequipment/types"
)

type mockLookoutEquipmentModelClient struct {
	mock.Mock
}

func (m *mockLookoutEquipmentModelClient) ListModels(
	ctx context.Context, params *lookoutequipment.ListModelsInput, _ ...func(*lookoutequipment.Options),
) (*lookoutequipment.ListModelsOutput, error) {
	args := m.Called(ctx, params)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*lookoutequipment.ListModelsOutput), args.Error(1)
}

func (m *mockLookoutEquipmentModelClient) DeleteModel(
	ctx context.Context, params *lookoutequipment.DeleteModelInput, _ ...func(*lookoutequipment.Options),
) (*lookoutequipment.DeleteModelOutput, error) {
	args := m.Called(ctx, params)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*lookoutequipment.DeleteModelOutput), args.Error(1)
}

func Test_Mock_LookoutEquipmentModel_List(t *testing.T) {
	a := assert.New(t)
	now := time.Now().UTC().Truncate(time.Second)

	mockSvc := new(mockLookoutEquipmentModelClient)
	firstPage := mock.MatchedBy(func(in *lookoutequipment.ListModelsInput) bool {
		return in.NextToken == nil
	})
	secondPage := mock.MatchedBy(func(in *lookoutequipment.ListModelsInput) bool {
		return ptr.ToString(in.NextToken) == "LookoutEquipmentModel-page-2"
	})

	page1 := &lookoutequipment.ListModelsOutput{
		ModelSummaries: []lookoutequipmenttypes.ModelSummary{{
			ModelName:   ptr.String("test-name"),
			ModelArn:    ptr.String("test-arn"),
			DatasetName: ptr.String("test-dataset-name"),
			Status:      lookoutequipmenttypes.ModelStatusSuccess,
			CreatedAt:   ptr.Time(now),
		}},
		NextToken: ptr.String("LookoutEquipmentModel-page-2"),
	}
	page2 := &lookoutequipment.ListModelsOutput{
		ModelSummaries: []lookoutequipmenttypes.ModelSummary{{
			ModelName: ptr.String("test-name-2"),
		}},
	}

	mockSvc.On("ListModels", mock.Anything, firstPage).Return(page1, nil).Once()
	mockSvc.On("ListModels", mock.Anything, secondPage).Return(page2, nil).Once()

	lister := LookoutEquipmentModelLister{mockSvc: mockSvc}

	resources, err := lister.List(context.TODO(), testListerOpts)
	a.Nil(err)
	a.Len(resources, 2)

	first := resources[0].(*LookoutEquipmentModel)
	a.Equal("test-name", *first.Name)
	a.Equal("test-arn", *first.ARN)
	a.Equal("test-dataset-name", *first.DatasetName)
	a.Equal(string(lookoutequipmenttypes.ModelStatusSuccess), first.Status)
	a.Equal(now, *first.CreatedAt)

	second := resources[1].(*LookoutEquipmentModel)
	a.Equal("test-name-2", *second.Name)
	mockSvc.AssertExpectations(t)
}

func Test_Mock_LookoutEquipmentModel_Remove(t *testing.T) {
	a := assert.New(t)
	now := time.Now().UTC().Truncate(time.Second)

	mockSvc := new(mockLookoutEquipmentModelClient)
	resource := LookoutEquipmentModel{
		svc:         mockSvc,
		Name:        ptr.String("test-name"),
		ARN:         ptr.String("test-arn"),
		DatasetName: ptr.String("test-dataset-name"),
		Status:      string(lookoutequipmenttypes.ModelStatusSuccess),
		CreatedAt:   ptr.Time(now),
	}

	mockSvc.On("DeleteModel", mock.Anything, &lookoutequipment.DeleteModelInput{
		ModelName: resource.Name,
	}).Return(&lookoutequipment.DeleteModelOutput{}, nil)

	err := resource.Remove(context.TODO())
	a.Nil(err)
	mockSvc.AssertExpectations(t)
}

func Test_LookoutEquipmentModel_Properties(t *testing.T) {
	a := assert.New(t)
	now := time.Now().UTC().Truncate(time.Second)

	resource := LookoutEquipmentModel{
		Name:        ptr.String("test-name"),
		ARN:         ptr.String("test-arn"),
		DatasetName: ptr.String("test-dataset-name"),
		Status:      string(lookoutequipmenttypes.ModelStatusSuccess),
		CreatedAt:   ptr.Time(now),
	}

	props := resource.Properties()
	a.Equal("test-name", props.Get("Name"))
	a.Equal("test-arn", props.Get("ARN"))
	a.Equal("test-dataset-name", props.Get("DatasetName"))
	a.Equal(string(lookoutequipmenttypes.ModelStatusSuccess), props.Get("Status"))
	a.Equal(now.Format(time.RFC3339), props.Get("CreatedAt"))

	a.Equal("test-name", resource.String())
}
