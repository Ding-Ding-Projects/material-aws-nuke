package resources

import (
	"context"
	"testing"
	"time"

	"github.com/gotidy/ptr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/healthlake"
	healthlaketypes "github.com/aws/aws-sdk-go-v2/service/healthlake/types"
)

type mockHealthLakeFHIRDatastoreClient struct {
	mock.Mock
}

func (m *mockHealthLakeFHIRDatastoreClient) ListFHIRDatastores(ctx context.Context,
	params *healthlake.ListFHIRDatastoresInput, _ ...func(*healthlake.Options),
) (*healthlake.ListFHIRDatastoresOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*healthlake.ListFHIRDatastoresOutput), args.Error(1)
}

func (m *mockHealthLakeFHIRDatastoreClient) ListTagsForResource(ctx context.Context,
	params *healthlake.ListTagsForResourceInput, _ ...func(*healthlake.Options),
) (*healthlake.ListTagsForResourceOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*healthlake.ListTagsForResourceOutput), args.Error(1)
}

func (m *mockHealthLakeFHIRDatastoreClient) DeleteFHIRDatastore(ctx context.Context,
	params *healthlake.DeleteFHIRDatastoreInput, _ ...func(*healthlake.Options),
) (*healthlake.DeleteFHIRDatastoreOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*healthlake.DeleteFHIRDatastoreOutput), args.Error(1)
}

func Test_HealthLakeFHIRDatastore_Properties(t *testing.T) {
	a := assert.New(t)
	now := time.Now().UTC().Truncate(time.Second)

	r := &HealthLakeFHIRDatastore{
		ID:          ptr.String("hlfd-id"),
		ARN:         ptr.String("hlfd-arn"),
		Name:        ptr.String("hlfd-name"),
		Status:      "hlfd-status",
		TypeVersion: "hlfd-type-version",
		CreatedAt:   &now,
		Tags:        map[string]string{"hlfd-tag": "hlfd-tag-value"},
	}

	props := r.Properties()

	a.Equal("hlfd-id", props.Get("ID"))
	a.Equal("hlfd-arn", props.Get("ARN"))
	a.Equal("hlfd-name", props.Get("Name"))
	a.Equal("hlfd-status", props.Get("Status"))
	a.Equal("hlfd-type-version", props.Get("TypeVersion"))
	a.Equal(now.Format(time.RFC3339), props.Get("CreatedAt"))
	a.Equal("hlfd-tag-value", props.Get("tag:hlfd-tag"))
}

func Test_HealthLakeFHIRDatastore_String(t *testing.T) {
	a := assert.New(t)

	r := &HealthLakeFHIRDatastore{
		Name: ptr.String("hlfd-name-string"),
	}

	a.Equal("hlfd-name-string", r.String())
}

func Test_HealthLakeFHIRDatastore_Filter_NotFiltered(t *testing.T) {
	a := assert.New(t)

	r := &HealthLakeFHIRDatastore{
		Status: string(healthlaketypes.DatastoreStatusActive),
	}

	err := r.Filter()
	a.NoError(err)
}

func Test_HealthLakeFHIRDatastore_Filter_Filtered1(t *testing.T) {
	a := assert.New(t)

	r := &HealthLakeFHIRDatastore{
		Status: string(healthlaketypes.DatastoreStatusDeleted),
	}

	err := r.Filter()
	a.Error(err)
	a.Contains(err.Error(), "already deleted")
}

func Test_Mock_HealthLakeFHIRDatastore_Remove(t *testing.T) {
	a := assert.New(t)

	mockSvc := new(mockHealthLakeFHIRDatastoreClient)

	r := &HealthLakeFHIRDatastore{
		svc: mockSvc,
		ID:  ptr.String("hlfd-id-remove"),
	}

	mockSvc.On("DeleteFHIRDatastore", mock.Anything, &healthlake.DeleteFHIRDatastoreInput{
		DatastoreId: ptr.String("hlfd-id-remove"),
	}).Return(&healthlake.DeleteFHIRDatastoreOutput{}, nil).Once()

	err := r.Remove(context.TODO())
	a.NoError(err)
	mockSvc.AssertExpectations(t)
}

func Test_Mock_HealthLakeFHIRDatastore_List(t *testing.T) {
	a := assert.New(t)
	tagKey := "hlfd-tag"
	tagValue := "hlfd-tag-value"
	now := time.Now().UTC().Truncate(time.Second)

	mockSvc := new(mockHealthLakeFHIRDatastoreClient)

	firstPage := mock.MatchedBy(func(in *healthlake.ListFHIRDatastoresInput) bool {
		return in.NextToken == nil
	})
	secondPage := mock.MatchedBy(func(in *healthlake.ListFHIRDatastoresInput) bool {
		return aws.ToString(in.NextToken) == "hlfd-page-2"
	})

	page1 := &healthlake.ListFHIRDatastoresOutput{
		DatastorePropertiesList: []healthlaketypes.DatastoreProperties{
			{
				DatastoreId:          ptr.String("hlfd-id-0"),
				DatastoreArn:         ptr.String("hlfd-arn-0"),
				DatastoreName:        ptr.String("hlfd-name-0"),
				DatastoreStatus:      "hlfd-status-0",
				DatastoreTypeVersion: "hlfd-type-version-0",
				CreatedAt:            &now,
			},
		},
		NextToken: ptr.String("hlfd-page-2"),
	}
	mockSvc.On("ListFHIRDatastores", mock.Anything, firstPage).Return(page1, nil).Once()

	page2 := &healthlake.ListFHIRDatastoresOutput{
		DatastorePropertiesList: []healthlaketypes.DatastoreProperties{
			{
				DatastoreId:          ptr.String("hlfd-id-1"),
				DatastoreArn:         ptr.String("hlfd-arn-1"),
				DatastoreName:        ptr.String("hlfd-name-1"),
				DatastoreStatus:      "hlfd-status-1",
				DatastoreTypeVersion: "hlfd-type-version-1",
				CreatedAt:            &now,
			},
		},
	}
	mockSvc.On("ListFHIRDatastores", mock.Anything, secondPage).Return(page2, nil).Once()

	mockSvc.On("ListTagsForResource", mock.Anything, mock.Anything).Return(&healthlake.ListTagsForResourceOutput{
		Tags: []healthlaketypes.Tag{
			{Key: ptr.String(tagKey), Value: ptr.String(tagValue)},
		},
	}, nil)

	lister := HealthLakeFHIRDatastoreLister{mockSvc: mockSvc}

	resources, err := lister.List(context.TODO(), testListerOpts)
	a.NoError(err)
	a.Len(resources, 2)

	r := resources[0].(*HealthLakeFHIRDatastore)
	a.Equal("hlfd-id-0", aws.ToString(r.ID))
	a.Equal("hlfd-arn-0", aws.ToString(r.ARN))
	a.Equal("hlfd-name-0", aws.ToString(r.Name))
	a.Equal("hlfd-status-0", r.Status)
	a.Equal("hlfd-type-version-0", r.TypeVersion)
	a.Equal(now, *r.CreatedAt)
	a.Equal(tagValue, r.Tags[tagKey])

	r = resources[1].(*HealthLakeFHIRDatastore)
	a.Equal("hlfd-id-1", aws.ToString(r.ID))
	a.Equal("hlfd-arn-1", aws.ToString(r.ARN))
	a.Equal("hlfd-name-1", aws.ToString(r.Name))
	a.Equal("hlfd-status-1", r.Status)
	a.Equal("hlfd-type-version-1", r.TypeVersion)
	a.Equal(now, *r.CreatedAt)
	a.Equal(tagValue, r.Tags[tagKey])

	mockSvc.AssertExpectations(t)
}
