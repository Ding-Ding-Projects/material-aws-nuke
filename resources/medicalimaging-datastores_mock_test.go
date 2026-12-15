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

type mockMedicalImagingDatastoreClient struct {
	mock.Mock
}

func (m *mockMedicalImagingDatastoreClient) ListDatastores(ctx context.Context,
	params *medicalimaging.ListDatastoresInput, _ ...func(*medicalimaging.Options),
) (*medicalimaging.ListDatastoresOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*medicalimaging.ListDatastoresOutput), args.Error(1)
}

func (m *mockMedicalImagingDatastoreClient) ListTagsForResource(ctx context.Context,
	params *medicalimaging.ListTagsForResourceInput, _ ...func(*medicalimaging.Options),
) (*medicalimaging.ListTagsForResourceOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*medicalimaging.ListTagsForResourceOutput), args.Error(1)
}

func (m *mockMedicalImagingDatastoreClient) DeleteDatastore(ctx context.Context,
	params *medicalimaging.DeleteDatastoreInput, _ ...func(*medicalimaging.Options),
) (*medicalimaging.DeleteDatastoreOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*medicalimaging.DeleteDatastoreOutput), args.Error(1)
}

func Test_Mock_MedicalImagingDatastore_List(t *testing.T) {
	a := assert.New(t)
	testTime := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	mockSvc := new(mockMedicalImagingDatastoreClient)

	mockSvc.On("ListDatastores", mock.Anything, mock.MatchedBy(func(in *medicalimaging.ListDatastoresInput) bool {
		return in.NextToken == nil
	})).Return(&medicalimaging.ListDatastoresOutput{
		DatastoreSummaries: []medicalimagingtypes.DatastoreSummary{
			{
				DatastoreId:     ptr.String("id-1"),
				DatastoreName:   ptr.String("name-1"),
				DatastoreArn:    ptr.String("arn-1"),
				DatastoreStatus: medicalimagingtypes.DatastoreStatusActive,
				CreatedAt:       &testTime,
				UpdatedAt:       &testTime,
			},
		},
		NextToken: ptr.String(mockNextPageToken),
	}, nil).Once()

	mockSvc.On("ListDatastores", mock.Anything, mock.MatchedBy(func(in *medicalimaging.ListDatastoresInput) bool {
		return ptr.ToString(in.NextToken) == mockNextPageToken
	})).Return(&medicalimaging.ListDatastoresOutput{
		DatastoreSummaries: []medicalimagingtypes.DatastoreSummary{
			{
				DatastoreId:     ptr.String("id-2"),
				DatastoreName:   ptr.String("name-2"),
				DatastoreArn:    ptr.String("arn-2"),
				DatastoreStatus: medicalimagingtypes.DatastoreStatusActive,
				CreatedAt:       &testTime,
				UpdatedAt:       &testTime,
			},
		},
	}, nil).Once()

	mockSvc.On("ListTagsForResource", mock.Anything, &medicalimaging.ListTagsForResourceInput{
		ResourceArn: ptr.String("arn-1"),
	}).Return(&medicalimaging.ListTagsForResourceOutput{
		Tags: map[string]string{"Environment": "test"},
	}, nil)

	mockSvc.On("ListTagsForResource", mock.Anything, &medicalimaging.ListTagsForResourceInput{
		ResourceArn: ptr.String("arn-2"),
	}).Return(&medicalimaging.ListTagsForResourceOutput{
		Tags: map[string]string{"Environment": "test"},
	}, nil)

	lister := MedicalImagingDatastoreLister{mockSvc: mockSvc}

	resources, err := lister.List(context.TODO(), testListerOpts)
	a.Nil(err)
	a.Len(resources, 2)

	first := resources[0].(*MedicalImagingDatastore)
	a.Equal("id-1", ptr.ToString(first.ID))
	a.Equal("name-1", ptr.ToString(first.Name))
	a.Equal("arn-1", ptr.ToString(first.ARN))
	a.Equal(string(medicalimagingtypes.DatastoreStatusActive), first.Status)
	a.Equal("test", first.Tags["Environment"])

	second := resources[1].(*MedicalImagingDatastore)
	a.Equal("name-2", second.String())

	mockSvc.AssertExpectations(t)
}

func Test_Mock_MedicalImagingDatastore_Remove(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockMedicalImagingDatastoreClient)

	resource := MedicalImagingDatastore{
		svc: mockSvc,
		ID:  ptr.String("id-1"),
	}

	mockSvc.On("DeleteDatastore", mock.Anything, &medicalimaging.DeleteDatastoreInput{
		DatastoreId: resource.ID,
	}).Return(&medicalimaging.DeleteDatastoreOutput{}, nil)

	err := resource.Remove(context.TODO())
	a.Nil(err)
	mockSvc.AssertExpectations(t)
}

func Test_MedicalImagingDatastore_Properties(t *testing.T) {
	a := assert.New(t)
	testTime := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)

	resource := MedicalImagingDatastore{
		ID:        ptr.String("id-1"),
		Name:      ptr.String("name-1"),
		ARN:       ptr.String("arn-1"),
		Status:    string(medicalimagingtypes.DatastoreStatusActive),
		CreatedAt: &testTime,
		UpdatedAt: &testTime,
		Tags:      map[string]string{"Environment": "test"},
	}

	props := resource.Properties()
	a.Equal("id-1", props.Get("ID"))
	a.Equal("name-1", props.Get("Name"))
	a.Equal("arn-1", props.Get("ARN"))
	a.Equal(string(medicalimagingtypes.DatastoreStatusActive), props.Get("Status"))
	a.Equal(testTime.Format(time.RFC3339), props.Get("CreatedAt"))
	a.Equal(testTime.Format(time.RFC3339), props.Get("UpdatedAt"))
	a.Equal("test", props.Get("tag:Environment"))
}

func Test_MedicalImagingDatastore_String(t *testing.T) {
	a := assert.New(t)

	resource := MedicalImagingDatastore{
		Name: ptr.String("name-1"),
	}

	a.Equal("name-1", resource.String())
}

func Test_MedicalImagingDatastore_Filter(t *testing.T) {
	cases := []struct {
		name      string
		resource  MedicalImagingDatastore
		expectErr bool
	}{
		{
			name:      "MedicalImagingDatastore active",
			resource:  MedicalImagingDatastore{Status: string(medicalimagingtypes.DatastoreStatusActive)},
			expectErr: false,
		},
		{
			name:      "MedicalImagingDatastore deleting",
			resource:  MedicalImagingDatastore{Status: string(medicalimagingtypes.DatastoreStatusDeleting)},
			expectErr: true,
		},
		{
			name:      "MedicalImagingDatastore deleted",
			resource:  MedicalImagingDatastore{Status: string(medicalimagingtypes.DatastoreStatusDeleted)},
			expectErr: true,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.resource.Filter()
			if tc.expectErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func Test_MedicalImagingDatastore_DependsOn(t *testing.T) {
	a := assert.New(t)

	resource := MedicalImagingDatastore{}
	a.Equal([]string{
		MedicalImagingImageSetResource,
	}, resource.DependsOn())
}
