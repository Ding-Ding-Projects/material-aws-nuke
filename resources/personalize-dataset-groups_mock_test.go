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

type mockPersonalizeDatasetGroupClient struct {
	mock.Mock
}

func (m *mockPersonalizeDatasetGroupClient) ListDatasetGroups(ctx context.Context,
	params *personalize.ListDatasetGroupsInput, _ ...func(*personalize.Options),
) (*personalize.ListDatasetGroupsOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*personalize.ListDatasetGroupsOutput), args.Error(1)
}

func (m *mockPersonalizeDatasetGroupClient) ListTagsForResource(ctx context.Context,
	params *personalize.ListTagsForResourceInput, _ ...func(*personalize.Options),
) (*personalize.ListTagsForResourceOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*personalize.ListTagsForResourceOutput), args.Error(1)
}

func (m *mockPersonalizeDatasetGroupClient) DeleteDatasetGroup(ctx context.Context,
	params *personalize.DeleteDatasetGroupInput, _ ...func(*personalize.Options),
) (*personalize.DeleteDatasetGroupOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*personalize.DeleteDatasetGroupOutput), args.Error(1)
}

func Test_Mock_PersonalizeDatasetGroup_List(t *testing.T) {
	a := assert.New(t)
	testTime := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	mockSvc := new(mockPersonalizeDatasetGroupClient)

	mockSvc.On("ListDatasetGroups", mock.Anything, mock.MatchedBy(func(in *personalize.ListDatasetGroupsInput) bool {
		return in.NextToken == nil
	})).Return(&personalize.ListDatasetGroupsOutput{
		DatasetGroups: []personalizetypes.DatasetGroupSummary{
			{
				Name:                ptr.String("name-1"),
				DatasetGroupArn:     ptr.String("arn-1"),
				Domain:              personalizetypes.DomainEcommerce,
				Status:              ptr.String("ACTIVE"),
				CreationDateTime:    &testTime,
				LastUpdatedDateTime: &testTime,
			},
		},
		NextToken: ptr.String(mockNextPageToken),
	}, nil).Once()

	mockSvc.On("ListDatasetGroups", mock.Anything, mock.MatchedBy(func(in *personalize.ListDatasetGroupsInput) bool {
		return ptr.ToString(in.NextToken) == mockNextPageToken
	})).Return(&personalize.ListDatasetGroupsOutput{
		DatasetGroups: []personalizetypes.DatasetGroupSummary{
			{
				Name:                ptr.String("name-2"),
				DatasetGroupArn:     ptr.String("arn-2"),
				Domain:              personalizetypes.DomainEcommerce,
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

	lister := PersonalizeDatasetGroupLister{mockSvc: mockSvc}

	resources, err := lister.List(context.TODO(), testListerOpts)
	a.Nil(err)
	a.Len(resources, 2)

	first := resources[0].(*PersonalizeDatasetGroup)
	a.Equal("name-1", ptr.ToString(first.Name))
	a.Equal("arn-1", ptr.ToString(first.ARN))
	a.Equal(string(personalizetypes.DomainEcommerce), first.Domain)
	a.Equal("ACTIVE", ptr.ToString(first.Status))
	a.Equal("test", first.Tags["Environment"])

	second := resources[1].(*PersonalizeDatasetGroup)
	a.Equal("name-2", second.String())

	mockSvc.AssertExpectations(t)
}

func Test_Mock_PersonalizeDatasetGroup_Remove(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockPersonalizeDatasetGroupClient)

	resource := PersonalizeDatasetGroup{
		svc: mockSvc,
		ARN: ptr.String("arn-1"),
	}

	mockSvc.On("DeleteDatasetGroup", mock.Anything, &personalize.DeleteDatasetGroupInput{
		DatasetGroupArn: resource.ARN,
	}).Return(&personalize.DeleteDatasetGroupOutput{}, nil)

	err := resource.Remove(context.TODO())
	a.Nil(err)
	mockSvc.AssertExpectations(t)
}

func Test_PersonalizeDatasetGroup_Properties(t *testing.T) {
	a := assert.New(t)
	testTime := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)

	resource := PersonalizeDatasetGroup{
		Name:          ptr.String("name-1"),
		ARN:           ptr.String("arn-1"),
		Domain:        string(personalizetypes.DomainEcommerce),
		Status:        ptr.String("ACTIVE"),
		CreatedAt:     &testTime,
		LastUpdatedAt: &testTime,
		Tags:          map[string]string{"Environment": "test"},
	}

	props := resource.Properties()
	a.Equal("name-1", props.Get("Name"))
	a.Equal("arn-1", props.Get("ARN"))
	a.Equal(string(personalizetypes.DomainEcommerce), props.Get("Domain"))
	a.Equal("ACTIVE", props.Get("Status"))
	a.Equal(testTime.Format(time.RFC3339), props.Get("CreatedAt"))
	a.Equal(testTime.Format(time.RFC3339), props.Get("LastUpdatedAt"))
	a.Equal("test", props.Get("tag:Environment"))
}

func Test_PersonalizeDatasetGroup_String(t *testing.T) {
	a := assert.New(t)

	resource := PersonalizeDatasetGroup{
		Name: ptr.String("name-1"),
	}

	a.Equal("name-1", resource.String())
}

func Test_PersonalizeDatasetGroup_Filter(t *testing.T) {
	cases := []struct {
		name      string
		resource  PersonalizeDatasetGroup
		expectErr bool
	}{
		{
			name:      "PersonalizeDatasetGroup active",
			resource:  PersonalizeDatasetGroup{Status: ptr.String("ACTIVE")},
			expectErr: false,
		},
		{
			name:      "PersonalizeDatasetGroup delete pending",
			resource:  PersonalizeDatasetGroup{Status: ptr.String("DELETE PENDING")},
			expectErr: true,
		},
		{
			name:      "PersonalizeDatasetGroup delete in progress",
			resource:  PersonalizeDatasetGroup{Status: ptr.String("DELETE IN_PROGRESS")},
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

func Test_PersonalizeDatasetGroup_DependsOn(t *testing.T) {
	a := assert.New(t)

	resource := PersonalizeDatasetGroup{}
	a.Equal([]string{
		PersonalizeCampaignResource,
		PersonalizeSolutionResource,
		PersonalizeRecommenderResource,
		PersonalizeEventTrackerResource,
		PersonalizeFilterResource,
		PersonalizeMetricAttributionResource,
		PersonalizeDatasetResource,
	}, resource.DependsOn())
}
