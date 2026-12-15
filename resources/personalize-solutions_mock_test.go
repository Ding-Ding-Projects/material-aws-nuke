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

type mockPersonalizeSolutionClient struct {
	mock.Mock
}

func (m *mockPersonalizeSolutionClient) ListSolutions(ctx context.Context,
	params *personalize.ListSolutionsInput, _ ...func(*personalize.Options),
) (*personalize.ListSolutionsOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*personalize.ListSolutionsOutput), args.Error(1)
}

func (m *mockPersonalizeSolutionClient) ListTagsForResource(ctx context.Context,
	params *personalize.ListTagsForResourceInput, _ ...func(*personalize.Options),
) (*personalize.ListTagsForResourceOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*personalize.ListTagsForResourceOutput), args.Error(1)
}

func (m *mockPersonalizeSolutionClient) DeleteSolution(ctx context.Context,
	params *personalize.DeleteSolutionInput, _ ...func(*personalize.Options),
) (*personalize.DeleteSolutionOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*personalize.DeleteSolutionOutput), args.Error(1)
}

func Test_Mock_PersonalizeSolution_List(t *testing.T) {
	a := assert.New(t)
	testTime := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	mockSvc := new(mockPersonalizeSolutionClient)

	mockSvc.On("ListSolutions", mock.Anything, mock.MatchedBy(func(in *personalize.ListSolutionsInput) bool {
		return in.NextToken == nil
	})).Return(&personalize.ListSolutionsOutput{
		Solutions: []personalizetypes.SolutionSummary{
			{
				Name:                ptr.String("name-1"),
				SolutionArn:         ptr.String("arn-1"),
				RecipeArn:           ptr.String("recipearn-1"),
				Status:              ptr.String("ACTIVE"),
				CreationDateTime:    &testTime,
				LastUpdatedDateTime: &testTime,
			},
		},
		NextToken: ptr.String(mockNextPageToken),
	}, nil).Once()

	mockSvc.On("ListSolutions", mock.Anything, mock.MatchedBy(func(in *personalize.ListSolutionsInput) bool {
		return ptr.ToString(in.NextToken) == mockNextPageToken
	})).Return(&personalize.ListSolutionsOutput{
		Solutions: []personalizetypes.SolutionSummary{
			{
				Name:                ptr.String("name-2"),
				SolutionArn:         ptr.String("arn-2"),
				RecipeArn:           ptr.String("recipearn-2"),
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

	lister := PersonalizeSolutionLister{mockSvc: mockSvc}

	resources, err := lister.List(context.TODO(), testListerOpts)
	a.Nil(err)
	a.Len(resources, 2)

	first := resources[0].(*PersonalizeSolution)
	a.Equal("name-1", ptr.ToString(first.Name))
	a.Equal("arn-1", ptr.ToString(first.ARN))
	a.Equal("recipearn-1", ptr.ToString(first.RecipeARN))
	a.Equal("ACTIVE", ptr.ToString(first.Status))
	a.Equal("test", first.Tags["Environment"])

	second := resources[1].(*PersonalizeSolution)
	a.Equal("name-2", second.String())

	mockSvc.AssertExpectations(t)
}

func Test_Mock_PersonalizeSolution_Remove(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockPersonalizeSolutionClient)

	resource := PersonalizeSolution{
		svc: mockSvc,
		ARN: ptr.String("arn-1"),
	}

	mockSvc.On("DeleteSolution", mock.Anything, &personalize.DeleteSolutionInput{
		SolutionArn: resource.ARN,
	}).Return(&personalize.DeleteSolutionOutput{}, nil)

	err := resource.Remove(context.TODO())
	a.Nil(err)
	mockSvc.AssertExpectations(t)
}

func Test_PersonalizeSolution_Properties(t *testing.T) {
	a := assert.New(t)
	testTime := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)

	resource := PersonalizeSolution{
		Name:          ptr.String("name-1"),
		ARN:           ptr.String("arn-1"),
		RecipeARN:     ptr.String("recipearn-1"),
		Status:        ptr.String("ACTIVE"),
		CreatedAt:     &testTime,
		LastUpdatedAt: &testTime,
		Tags:          map[string]string{"Environment": "test"},
	}

	props := resource.Properties()
	a.Equal("name-1", props.Get("Name"))
	a.Equal("arn-1", props.Get("ARN"))
	a.Equal("recipearn-1", props.Get("RecipeARN"))
	a.Equal("ACTIVE", props.Get("Status"))
	a.Equal(testTime.Format(time.RFC3339), props.Get("CreatedAt"))
	a.Equal(testTime.Format(time.RFC3339), props.Get("LastUpdatedAt"))
	a.Equal("test", props.Get("tag:Environment"))
}

func Test_PersonalizeSolution_String(t *testing.T) {
	a := assert.New(t)

	resource := PersonalizeSolution{
		Name: ptr.String("name-1"),
	}

	a.Equal("name-1", resource.String())
}

func Test_PersonalizeSolution_Filter(t *testing.T) {
	cases := []struct {
		name      string
		resource  PersonalizeSolution
		expectErr bool
	}{
		{
			name:      "PersonalizeSolution active",
			resource:  PersonalizeSolution{Status: ptr.String("ACTIVE")},
			expectErr: false,
		},
		{
			name:      "PersonalizeSolution delete pending",
			resource:  PersonalizeSolution{Status: ptr.String("DELETE PENDING")},
			expectErr: true,
		},
		{
			name:      "PersonalizeSolution delete in progress",
			resource:  PersonalizeSolution{Status: ptr.String("DELETE IN_PROGRESS")},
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

func Test_PersonalizeSolution_DependsOn(t *testing.T) {
	a := assert.New(t)

	resource := PersonalizeSolution{}
	a.Equal([]string{
		PersonalizeCampaignResource,
	}, resource.DependsOn())
}
