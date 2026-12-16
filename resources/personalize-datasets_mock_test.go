package resources

import (
	"context"
	"testing"
	"time"

	"github.com/gotidy/ptr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"github.com/aws/aws-sdk-go-v2/service/personalize"
	personalizetypes "github.com/aws/aws-sdk-go-v2/service/personalize/types"
)

type mockPersonalizeDatasetClient struct {
	mock.Mock
}

func (m *mockPersonalizeDatasetClient) ListDatasets(ctx context.Context,
	params *personalize.ListDatasetsInput, _ ...func(*personalize.Options),
) (*personalize.ListDatasetsOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*personalize.ListDatasetsOutput), args.Error(1)
}

func (m *mockPersonalizeDatasetClient) ListTagsForResource(ctx context.Context,
	params *personalize.ListTagsForResourceInput, _ ...func(*personalize.Options),
) (*personalize.ListTagsForResourceOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*personalize.ListTagsForResourceOutput), args.Error(1)
}

func (m *mockPersonalizeDatasetClient) DeleteDataset(ctx context.Context,
	params *personalize.DeleteDatasetInput, _ ...func(*personalize.Options),
) (*personalize.DeleteDatasetOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*personalize.DeleteDatasetOutput), args.Error(1)
}

func Test_Mock_PersonalizeDataset_List(t *testing.T) {
	a := assert.New(t)
	testTime := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	mockSvc := new(mockPersonalizeDatasetClient)

	mockSvc.On("ListDatasets", mock.Anything, mock.MatchedBy(func(in *personalize.ListDatasetsInput) bool {
		return in.NextToken == nil
	})).Return(&personalize.ListDatasetsOutput{
		Datasets: []personalizetypes.DatasetSummary{
			{
				Name:                ptr.String("name-1"),
				DatasetArn:          ptr.String("arn-1"),
				DatasetType:         ptr.String("Interactions"),
				Status:              ptr.String("ACTIVE"),
				CreationDateTime:    &testTime,
				LastUpdatedDateTime: &testTime,
			},
		},
		NextToken: ptr.String(mockNextPageToken),
	}, nil).Once()

	mockSvc.On("ListDatasets", mock.Anything, mock.MatchedBy(func(in *personalize.ListDatasetsInput) bool {
		return ptr.ToString(in.NextToken) == mockNextPageToken
	})).Return(&personalize.ListDatasetsOutput{
		Datasets: []personalizetypes.DatasetSummary{
			{
				Name:                ptr.String("name-2"),
				DatasetArn:          ptr.String("arn-2"),
				DatasetType:         ptr.String("Interactions"),
				Status:              ptr.String("ACTIVE"),
				CreationDateTime:    &testTime,
				LastUpdatedDateTime: &testTime,
			},
		},
	}, nil).Once()

	mockSvc.On("ListTagsForResource", mock.Anything, &personalize.ListTagsForResourceInput{
		ResourceArn: ptr.String("arn-1"),
	}).Return(&personalize.ListTagsForResourceOutput{
		Tags: []personalizetypes.Tag{{TagKey: ptr.String("Environment"), TagValue: ptr.String("test")}},
	}, nil)

	mockSvc.On("ListTagsForResource", mock.Anything, &personalize.ListTagsForResourceInput{
		ResourceArn: ptr.String("arn-2"),
	}).Return(&personalize.ListTagsForResourceOutput{
		Tags: []personalizetypes.Tag{{TagKey: ptr.String("Environment"), TagValue: ptr.String("test")}},
	}, nil)

	lister := PersonalizeDatasetLister{mockSvc: mockSvc}

	resources, err := lister.List(context.TODO(), testListerOpts)
	a.Nil(err)
	a.Len(resources, 2)

	first := resources[0].(*PersonalizeDataset)
	a.Equal("name-1", ptr.ToString(first.Name))
	a.Equal("arn-1", ptr.ToString(first.ARN))
	a.Equal("Interactions", ptr.ToString(first.DatasetType))
	a.Equal("ACTIVE", ptr.ToString(first.Status))
	a.Equal("test", first.Tags["Environment"])

	second := resources[1].(*PersonalizeDataset)
	a.Equal("name-2", second.String())

	mockSvc.AssertExpectations(t)
}

func Test_Mock_PersonalizeDataset_Remove(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockPersonalizeDatasetClient)

	resource := PersonalizeDataset{
		svc: mockSvc,
		ARN: ptr.String("arn-1"),
	}

	mockSvc.On("DeleteDataset", mock.Anything, &personalize.DeleteDatasetInput{
		DatasetArn: resource.ARN,
	}).Return(&personalize.DeleteDatasetOutput{}, nil)

	err := resource.Remove(context.TODO())
	a.Nil(err)
	mockSvc.AssertExpectations(t)
}

func Test_PersonalizeDataset_Properties(t *testing.T) {
	a := assert.New(t)
	testTime := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)

	resource := PersonalizeDataset{
		Name:          ptr.String("name-1"),
		ARN:           ptr.String("arn-1"),
		DatasetType:   ptr.String("Interactions"),
		Status:        ptr.String("ACTIVE"),
		CreatedAt:     &testTime,
		LastUpdatedAt: &testTime,
		Tags:          map[string]string{"Environment": "test"},
	}

	props := resource.Properties()
	a.Equal("name-1", props.Get("Name"))
	a.Equal("arn-1", props.Get("ARN"))
	a.Equal("Interactions", props.Get("DatasetType"))
	a.Equal("ACTIVE", props.Get("Status"))
	a.Equal(testTime.Format(time.RFC3339), props.Get("CreatedAt"))
	a.Equal(testTime.Format(time.RFC3339), props.Get("LastUpdatedAt"))
	a.Equal("test", props.Get("tag:Environment"))
}

func Test_PersonalizeDataset_String(t *testing.T) {
	a := assert.New(t)

	resource := PersonalizeDataset{
		Name: ptr.String("name-1"),
	}

	a.Equal("name-1", resource.String())
}

func Test_PersonalizeDataset_Filter(t *testing.T) {
	cases := []struct {
		name      string
		resource  PersonalizeDataset
		expectErr bool
	}{
		{
			name:      "PersonalizeDataset active",
			resource:  PersonalizeDataset{Status: ptr.String("ACTIVE")},
			expectErr: false,
		},
		{
			name:      "PersonalizeDataset delete pending",
			resource:  PersonalizeDataset{Status: ptr.String("DELETE PENDING")},
			expectErr: true,
		},
		{
			name:      "PersonalizeDataset delete in progress",
			resource:  PersonalizeDataset{Status: ptr.String("DELETE IN_PROGRESS")},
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

func Test_PersonalizeDataset_DependsOn(t *testing.T) {
	a := assert.New(t)

	resource := PersonalizeDataset{}
	a.Equal([]string{
		PersonalizeSolutionResource,
		PersonalizeRecommenderResource,
		PersonalizeEventTrackerResource,
		PersonalizeFilterResource,
		PersonalizeMetricAttributionResource,
	}, resource.DependsOn())
}
