package resources

import (
	"context"
	"testing"
	"time"

	"github.com/gotidy/ptr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"github.com/aws/aws-sdk-go-v2/service/medicalimaging"
	medicalimagingtypes "github.com/aws/aws-sdk-go-v2/service/medicalimaging/types"
)

type mockMedicalImagingImageSetClient struct {
	mock.Mock
}

func (m *mockMedicalImagingImageSetClient) ListDatastores(ctx context.Context,
	params *medicalimaging.ListDatastoresInput, _ ...func(*medicalimaging.Options),
) (*medicalimaging.ListDatastoresOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*medicalimaging.ListDatastoresOutput), args.Error(1)
}

func (m *mockMedicalImagingImageSetClient) SearchImageSets(ctx context.Context,
	params *medicalimaging.SearchImageSetsInput, _ ...func(*medicalimaging.Options),
) (*medicalimaging.SearchImageSetsOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*medicalimaging.SearchImageSetsOutput), args.Error(1)
}

func (m *mockMedicalImagingImageSetClient) DeleteImageSet(ctx context.Context,
	params *medicalimaging.DeleteImageSetInput, _ ...func(*medicalimaging.Options),
) (*medicalimaging.DeleteImageSetOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*medicalimaging.DeleteImageSetOutput), args.Error(1)
}

func Test_Mock_MedicalImagingImageSet_List(t *testing.T) {
	a := assert.New(t)
	testTime := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	mockSvc := new(mockMedicalImagingImageSetClient)

	mockSvc.On("ListDatastores", mock.Anything, mock.Anything).Return(&medicalimaging.ListDatastoresOutput{
		DatastoreSummaries: []medicalimagingtypes.DatastoreSummary{
			{DatastoreId: ptr.String(testParentID), DatastoreStatus: medicalimagingtypes.DatastoreStatusActive},
		},
	}, nil)

	mockSvc.On("SearchImageSets", mock.Anything, mock.MatchedBy(func(in *medicalimaging.SearchImageSetsInput) bool {
		return in.NextToken == nil && ptr.ToString(in.DatastoreId) == testParentID
	})).Return(&medicalimaging.SearchImageSetsOutput{
		ImageSetsMetadataSummaries: []medicalimagingtypes.ImageSetsMetadataSummary{
			{
				ImageSetId:  ptr.String("id-1"),
				Version:     ptr.Int32(5),
				IsPrimary:   ptr.Bool(true),
				StorageTier: medicalimagingtypes.StorageTierFrequentAccess,
				CreatedAt:   &testTime,
				UpdatedAt:   &testTime,
			},
		},
		NextToken: ptr.String(mockNextPageToken),
	}, nil).Once()

	mockSvc.On("SearchImageSets", mock.Anything, mock.MatchedBy(func(in *medicalimaging.SearchImageSetsInput) bool {
		return ptr.ToString(in.NextToken) == mockNextPageToken
	})).Return(&medicalimaging.SearchImageSetsOutput{
		ImageSetsMetadataSummaries: []medicalimagingtypes.ImageSetsMetadataSummary{
			{
				ImageSetId:  ptr.String("id-2"),
				Version:     ptr.Int32(5),
				IsPrimary:   ptr.Bool(true),
				StorageTier: medicalimagingtypes.StorageTierFrequentAccess,
				CreatedAt:   &testTime,
				UpdatedAt:   &testTime,
			},
		},
	}, nil).Once()

	lister := MedicalImagingImageSetLister{mockSvc: mockSvc}

	resources, err := lister.List(context.TODO(), testListerOpts)
	a.Nil(err)
	a.Len(resources, 2)

	first := resources[0].(*MedicalImagingImageSet)
	a.Equal("id-1", ptr.ToString(first.ID))
	a.Equal(testParentID, ptr.ToString(first.DatastoreID))
	a.Equal(string(medicalimagingtypes.StorageTierFrequentAccess), first.StorageTier)

	second := resources[1].(*MedicalImagingImageSet)
	a.Equal("id-2", second.String())

	mockSvc.AssertExpectations(t)
}

func Test_Mock_MedicalImagingImageSet_Remove(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockMedicalImagingImageSetClient)

	resource := MedicalImagingImageSet{
		svc:         mockSvc,
		ID:          ptr.String("id-1"),
		DatastoreID: ptr.String(testParentID),
	}

	mockSvc.On("DeleteImageSet", mock.Anything, &medicalimaging.DeleteImageSetInput{
		DatastoreId: resource.DatastoreID,
		ImageSetId:  resource.ID,
	}).Return(&medicalimaging.DeleteImageSetOutput{}, nil)

	err := resource.Remove(context.TODO())
	a.Nil(err)
	mockSvc.AssertExpectations(t)
}

func Test_MedicalImagingImageSet_Properties(t *testing.T) {
	a := assert.New(t)
	testTime := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)

	resource := MedicalImagingImageSet{
		ID:          ptr.String("id-1"),
		DatastoreID: ptr.String(testParentID),
		Version:     ptr.Int32(5),
		IsPrimary:   ptr.Bool(true),
		StorageTier: string(medicalimagingtypes.StorageTierFrequentAccess),
		CreatedAt:   &testTime,
		UpdatedAt:   &testTime,
	}

	props := resource.Properties()
	a.Equal("id-1", props.Get("ID"))
	a.Equal(testParentID, props.Get("DatastoreID"))
	a.Equal("5", props.Get("Version"))
	a.Equal("true", props.Get("IsPrimary"))
	a.Equal(string(medicalimagingtypes.StorageTierFrequentAccess), props.Get("StorageTier"))
	a.Equal(testTime.Format(time.RFC3339), props.Get("CreatedAt"))
	a.Equal(testTime.Format(time.RFC3339), props.Get("UpdatedAt"))
}

func Test_MedicalImagingImageSet_String(t *testing.T) {
	a := assert.New(t)

	resource := MedicalImagingImageSet{
		ID: ptr.String("id-1"),
	}

	a.Equal("id-1", resource.String())
}
