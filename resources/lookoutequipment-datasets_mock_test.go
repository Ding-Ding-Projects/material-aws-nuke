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

type mockLookoutEquipmentDatasetClient struct {
	mock.Mock
}

func (m *mockLookoutEquipmentDatasetClient) ListDatasets(
	ctx context.Context, params *lookoutequipment.ListDatasetsInput, _ ...func(*lookoutequipment.Options),
) (*lookoutequipment.ListDatasetsOutput, error) {
	args := m.Called(ctx, params)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*lookoutequipment.ListDatasetsOutput), args.Error(1)
}

func (m *mockLookoutEquipmentDatasetClient) DeleteDataset(
	ctx context.Context, params *lookoutequipment.DeleteDatasetInput, _ ...func(*lookoutequipment.Options),
) (*lookoutequipment.DeleteDatasetOutput, error) {
	args := m.Called(ctx, params)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*lookoutequipment.DeleteDatasetOutput), args.Error(1)
}

func Test_Mock_LookoutEquipmentDataset_List(t *testing.T) {
	a := assert.New(t)
	now := time.Now().UTC().Truncate(time.Second)

	mockSvc := new(mockLookoutEquipmentDatasetClient)
	firstPage := mock.MatchedBy(func(in *lookoutequipment.ListDatasetsInput) bool {
		return in.NextToken == nil
	})
	secondPage := mock.MatchedBy(func(in *lookoutequipment.ListDatasetsInput) bool {
		return ptr.ToString(in.NextToken) == "LookoutEquipmentDataset-page-2"
	})

	page1 := &lookoutequipment.ListDatasetsOutput{
		DatasetSummaries: []lookoutequipmenttypes.DatasetSummary{{
			DatasetName: ptr.String("test-name"),
			DatasetArn:  ptr.String("test-arn"),
			Status:      lookoutequipmenttypes.DatasetStatusActive,
			CreatedAt:   ptr.Time(now),
		}},
		NextToken: ptr.String("LookoutEquipmentDataset-page-2"),
	}
	page2 := &lookoutequipment.ListDatasetsOutput{
		DatasetSummaries: []lookoutequipmenttypes.DatasetSummary{{
			DatasetName: ptr.String("test-name-2"),
		}},
	}

	mockSvc.On("ListDatasets", mock.Anything, firstPage).Return(page1, nil).Once()
	mockSvc.On("ListDatasets", mock.Anything, secondPage).Return(page2, nil).Once()

	lister := LookoutEquipmentDatasetLister{mockSvc: mockSvc}

	resources, err := lister.List(context.TODO(), testListerOpts)
	a.Nil(err)
	a.Len(resources, 2)

	first := resources[0].(*LookoutEquipmentDataset)
	a.Equal("test-name", *first.Name)
	a.Equal("test-arn", *first.ARN)
	a.Equal(string(lookoutequipmenttypes.DatasetStatusActive), first.Status)
	a.Equal(now, *first.CreatedAt)

	second := resources[1].(*LookoutEquipmentDataset)
	a.Equal("test-name-2", *second.Name)
	mockSvc.AssertExpectations(t)
}

func Test_Mock_LookoutEquipmentDataset_Remove(t *testing.T) {
	a := assert.New(t)
	now := time.Now().UTC().Truncate(time.Second)

	mockSvc := new(mockLookoutEquipmentDatasetClient)
	resource := LookoutEquipmentDataset{
		svc:       mockSvc,
		Name:      ptr.String("test-name"),
		ARN:       ptr.String("test-arn"),
		Status:    string(lookoutequipmenttypes.DatasetStatusActive),
		CreatedAt: ptr.Time(now),
	}

	mockSvc.On("DeleteDataset", mock.Anything, &lookoutequipment.DeleteDatasetInput{
		DatasetName: resource.Name,
	}).Return(&lookoutequipment.DeleteDatasetOutput{}, nil)

	err := resource.Remove(context.TODO())
	a.Nil(err)
	mockSvc.AssertExpectations(t)
}

func Test_LookoutEquipmentDataset_Properties(t *testing.T) {
	a := assert.New(t)
	now := time.Now().UTC().Truncate(time.Second)

	resource := LookoutEquipmentDataset{
		Name:      ptr.String("test-name"),
		ARN:       ptr.String("test-arn"),
		Status:    string(lookoutequipmenttypes.DatasetStatusActive),
		CreatedAt: ptr.Time(now),
	}

	props := resource.Properties()
	a.Equal("test-name", props.Get("Name"))
	a.Equal("test-arn", props.Get("ARN"))
	a.Equal(string(lookoutequipmenttypes.DatasetStatusActive), props.Get("Status"))
	a.Equal(now.Format(time.RFC3339), props.Get("CreatedAt"))

	a.Equal("test-name", resource.String())
}
