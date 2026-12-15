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

type mockPersonalizeFilterClient struct {
	mock.Mock
}

func (m *mockPersonalizeFilterClient) ListFilters(ctx context.Context,
	params *personalize.ListFiltersInput, _ ...func(*personalize.Options),
) (*personalize.ListFiltersOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*personalize.ListFiltersOutput), args.Error(1)
}

func (m *mockPersonalizeFilterClient) ListTagsForResource(ctx context.Context,
	params *personalize.ListTagsForResourceInput, _ ...func(*personalize.Options),
) (*personalize.ListTagsForResourceOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*personalize.ListTagsForResourceOutput), args.Error(1)
}

func (m *mockPersonalizeFilterClient) DeleteFilter(ctx context.Context,
	params *personalize.DeleteFilterInput, _ ...func(*personalize.Options),
) (*personalize.DeleteFilterOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*personalize.DeleteFilterOutput), args.Error(1)
}

func Test_Mock_PersonalizeFilter_List(t *testing.T) {
	a := assert.New(t)
	testTime := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	mockSvc := new(mockPersonalizeFilterClient)

	mockSvc.On("ListFilters", mock.Anything, mock.MatchedBy(func(in *personalize.ListFiltersInput) bool {
		return in.NextToken == nil
	})).Return(&personalize.ListFiltersOutput{
		Filters: []personalizetypes.FilterSummary{
			{
				Name:                ptr.String("name-1"),
				FilterArn:           ptr.String("arn-1"),
				DatasetGroupArn:     ptr.String("datasetgrouparn-1"),
				Status:              ptr.String("ACTIVE"),
				CreationDateTime:    &testTime,
				LastUpdatedDateTime: &testTime,
			},
		},
		NextToken: ptr.String(mockNextPageToken),
	}, nil).Once()

	mockSvc.On("ListFilters", mock.Anything, mock.MatchedBy(func(in *personalize.ListFiltersInput) bool {
		return ptr.ToString(in.NextToken) == mockNextPageToken
	})).Return(&personalize.ListFiltersOutput{
		Filters: []personalizetypes.FilterSummary{
			{
				Name:                ptr.String("name-2"),
				FilterArn:           ptr.String("arn-2"),
				DatasetGroupArn:     ptr.String("datasetgrouparn-2"),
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

	lister := PersonalizeFilterLister{mockSvc: mockSvc}

	resources, err := lister.List(context.TODO(), testListerOpts)
	a.Nil(err)
	a.Len(resources, 2)

	first := resources[0].(*PersonalizeFilter)
	a.Equal("name-1", ptr.ToString(first.Name))
	a.Equal("arn-1", ptr.ToString(first.ARN))
	a.Equal("datasetgrouparn-1", ptr.ToString(first.DatasetGroupARN))
	a.Equal("ACTIVE", ptr.ToString(first.Status))
	a.Equal("test", first.Tags["Environment"])

	second := resources[1].(*PersonalizeFilter)
	a.Equal("name-2", second.String())

	mockSvc.AssertExpectations(t)
}

func Test_Mock_PersonalizeFilter_Remove(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockPersonalizeFilterClient)

	resource := PersonalizeFilter{
		svc: mockSvc,
		ARN: ptr.String("arn-1"),
	}

	mockSvc.On("DeleteFilter", mock.Anything, &personalize.DeleteFilterInput{
		FilterArn: resource.ARN,
	}).Return(&personalize.DeleteFilterOutput{}, nil)

	err := resource.Remove(context.TODO())
	a.Nil(err)
	mockSvc.AssertExpectations(t)
}

func Test_PersonalizeFilter_Properties(t *testing.T) {
	a := assert.New(t)
	testTime := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)

	resource := PersonalizeFilter{
		Name:            ptr.String("name-1"),
		ARN:             ptr.String("arn-1"),
		DatasetGroupARN: ptr.String("datasetgrouparn-1"),
		Status:          ptr.String("ACTIVE"),
		CreatedAt:       &testTime,
		LastUpdatedAt:   &testTime,
		Tags:            map[string]string{"Environment": "test"},
	}

	props := resource.Properties()
	a.Equal("name-1", props.Get("Name"))
	a.Equal("arn-1", props.Get("ARN"))
	a.Equal("datasetgrouparn-1", props.Get("DatasetGroupARN"))
	a.Equal("ACTIVE", props.Get("Status"))
	a.Equal(testTime.Format(time.RFC3339), props.Get("CreatedAt"))
	a.Equal(testTime.Format(time.RFC3339), props.Get("LastUpdatedAt"))
	a.Equal("test", props.Get("tag:Environment"))
}

func Test_PersonalizeFilter_String(t *testing.T) {
	a := assert.New(t)

	resource := PersonalizeFilter{
		Name: ptr.String("name-1"),
	}

	a.Equal("name-1", resource.String())
}

func Test_PersonalizeFilter_Filter(t *testing.T) {
	cases := []struct {
		name      string
		resource  PersonalizeFilter
		expectErr bool
	}{
		{
			name:      "PersonalizeFilter active",
			resource:  PersonalizeFilter{Status: ptr.String("ACTIVE")},
			expectErr: false,
		},
		{
			name:      "PersonalizeFilter delete pending",
			resource:  PersonalizeFilter{Status: ptr.String("DELETE PENDING")},
			expectErr: true,
		},
		{
			name:      "PersonalizeFilter delete in progress",
			resource:  PersonalizeFilter{Status: ptr.String("DELETE IN_PROGRESS")},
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
