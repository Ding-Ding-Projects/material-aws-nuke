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

type mockPersonalizeMetricAttributionClient struct {
	mock.Mock
}

func (m *mockPersonalizeMetricAttributionClient) ListMetricAttributions(ctx context.Context,
	params *personalize.ListMetricAttributionsInput, _ ...func(*personalize.Options),
) (*personalize.ListMetricAttributionsOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*personalize.ListMetricAttributionsOutput), args.Error(1)
}

func (m *mockPersonalizeMetricAttributionClient) ListTagsForResource(ctx context.Context,
	params *personalize.ListTagsForResourceInput, _ ...func(*personalize.Options),
) (*personalize.ListTagsForResourceOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*personalize.ListTagsForResourceOutput), args.Error(1)
}

func (m *mockPersonalizeMetricAttributionClient) DeleteMetricAttribution(ctx context.Context,
	params *personalize.DeleteMetricAttributionInput, _ ...func(*personalize.Options),
) (*personalize.DeleteMetricAttributionOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*personalize.DeleteMetricAttributionOutput), args.Error(1)
}

func Test_Mock_PersonalizeMetricAttribution_List(t *testing.T) {
	a := assert.New(t)
	testTime := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	mockSvc := new(mockPersonalizeMetricAttributionClient)

	mockSvc.On("ListMetricAttributions", mock.Anything, mock.MatchedBy(func(in *personalize.ListMetricAttributionsInput) bool {
		return in.NextToken == nil
	})).Return(&personalize.ListMetricAttributionsOutput{
		MetricAttributions: []personalizetypes.MetricAttributionSummary{
			{
				Name:                 ptr.String("name-1"),
				MetricAttributionArn: ptr.String("arn-1"),
				Status:               ptr.String("ACTIVE"),
				CreationDateTime:     &testTime,
				LastUpdatedDateTime:  &testTime,
			},
		},
		NextToken: ptr.String(mockNextPageToken),
	}, nil).Once()

	mockSvc.On("ListMetricAttributions", mock.Anything, mock.MatchedBy(func(in *personalize.ListMetricAttributionsInput) bool {
		return ptr.ToString(in.NextToken) == mockNextPageToken
	})).Return(&personalize.ListMetricAttributionsOutput{
		MetricAttributions: []personalizetypes.MetricAttributionSummary{
			{
				Name:                 ptr.String("name-2"),
				MetricAttributionArn: ptr.String("arn-2"),
				Status:               ptr.String("ACTIVE"),
				CreationDateTime:     &testTime,
				LastUpdatedDateTime:  &testTime,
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

	lister := PersonalizeMetricAttributionLister{mockSvc: mockSvc}

	resources, err := lister.List(context.TODO(), testListerOpts)
	a.Nil(err)
	a.Len(resources, 2)

	first := resources[0].(*PersonalizeMetricAttribution)
	a.Equal("name-1", ptr.ToString(first.Name))
	a.Equal("arn-1", ptr.ToString(first.ARN))
	a.Equal("ACTIVE", ptr.ToString(first.Status))
	a.Equal("test", first.Tags["Environment"])

	second := resources[1].(*PersonalizeMetricAttribution)
	a.Equal("name-2", second.String())

	mockSvc.AssertExpectations(t)
}

func Test_Mock_PersonalizeMetricAttribution_Remove(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockPersonalizeMetricAttributionClient)

	resource := PersonalizeMetricAttribution{
		svc: mockSvc,
		ARN: ptr.String("arn-1"),
	}

	mockSvc.On("DeleteMetricAttribution", mock.Anything, &personalize.DeleteMetricAttributionInput{
		MetricAttributionArn: resource.ARN,
	}).Return(&personalize.DeleteMetricAttributionOutput{}, nil)

	err := resource.Remove(context.TODO())
	a.Nil(err)
	mockSvc.AssertExpectations(t)
}

func Test_PersonalizeMetricAttribution_Properties(t *testing.T) {
	a := assert.New(t)
	testTime := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)

	resource := PersonalizeMetricAttribution{
		Name:          ptr.String("name-1"),
		ARN:           ptr.String("arn-1"),
		Status:        ptr.String("ACTIVE"),
		CreatedAt:     &testTime,
		LastUpdatedAt: &testTime,
		Tags:          map[string]string{"Environment": "test"},
	}

	props := resource.Properties()
	a.Equal("name-1", props.Get("Name"))
	a.Equal("arn-1", props.Get("ARN"))
	a.Equal("ACTIVE", props.Get("Status"))
	a.Equal(testTime.Format(time.RFC3339), props.Get("CreatedAt"))
	a.Equal(testTime.Format(time.RFC3339), props.Get("LastUpdatedAt"))
	a.Equal("test", props.Get("tag:Environment"))
}

func Test_PersonalizeMetricAttribution_String(t *testing.T) {
	a := assert.New(t)

	resource := PersonalizeMetricAttribution{
		Name: ptr.String("name-1"),
	}

	a.Equal("name-1", resource.String())
}

func Test_PersonalizeMetricAttribution_Filter(t *testing.T) {
	cases := []struct {
		name      string
		resource  PersonalizeMetricAttribution
		expectErr bool
	}{
		{
			name:      "PersonalizeMetricAttribution active",
			resource:  PersonalizeMetricAttribution{Status: ptr.String("ACTIVE")},
			expectErr: false,
		},
		{
			name:      "PersonalizeMetricAttribution delete pending",
			resource:  PersonalizeMetricAttribution{Status: ptr.String("DELETE PENDING")},
			expectErr: true,
		},
		{
			name:      "PersonalizeMetricAttribution delete in progress",
			resource:  PersonalizeMetricAttribution{Status: ptr.String("DELETE IN_PROGRESS")},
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
