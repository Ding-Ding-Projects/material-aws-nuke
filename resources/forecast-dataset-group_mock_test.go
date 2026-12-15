package resources

import (
	"context"
	"testing"
	"time"

	"github.com/gotidy/ptr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/forecast"
	forecasttypes "github.com/aws/aws-sdk-go-v2/service/forecast/types"
)

type mockForecastDatasetGroupClient struct {
	mock.Mock
}

func (m *mockForecastDatasetGroupClient) ListDatasetGroups(ctx context.Context,
	params *forecast.ListDatasetGroupsInput, _ ...func(*forecast.Options),
) (*forecast.ListDatasetGroupsOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*forecast.ListDatasetGroupsOutput), args.Error(1)
}

func (m *mockForecastDatasetGroupClient) ListTagsForResource(ctx context.Context,
	params *forecast.ListTagsForResourceInput, _ ...func(*forecast.Options),
) (*forecast.ListTagsForResourceOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*forecast.ListTagsForResourceOutput), args.Error(1)
}

func (m *mockForecastDatasetGroupClient) DeleteResourceTree(ctx context.Context,
	params *forecast.DeleteResourceTreeInput, _ ...func(*forecast.Options),
) (*forecast.DeleteResourceTreeOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*forecast.DeleteResourceTreeOutput), args.Error(1)
}

func Test_ForecastDatasetGroup_Properties(t *testing.T) {
	a := assert.New(t)
	now := time.Now().UTC().Truncate(time.Second)

	r := &ForecastDatasetGroup{
		ARN:       ptr.String("fdg-arn"),
		Name:      ptr.String("fdg-name"),
		CreatedAt: &now,
		Tags:      map[string]string{"fdg-tag": "fdg-tag-value"},
	}

	props := r.Properties()

	a.Equal("fdg-arn", props.Get("ARN"))
	a.Equal("fdg-name", props.Get("Name"))
	a.Equal(now.Format(time.RFC3339), props.Get("CreatedAt"))
	a.Equal("fdg-tag-value", props.Get("tag:fdg-tag"))
}

func Test_ForecastDatasetGroup_String(t *testing.T) {
	a := assert.New(t)

	r := &ForecastDatasetGroup{
		Name: ptr.String("fdg-name-string"),
	}

	a.Equal("fdg-name-string", r.String())
}

func Test_Mock_ForecastDatasetGroup_Remove(t *testing.T) {
	a := assert.New(t)

	mockSvc := new(mockForecastDatasetGroupClient)

	r := &ForecastDatasetGroup{
		svc: mockSvc,
		ARN: ptr.String("fdg-arn-remove"),
	}

	mockSvc.On("DeleteResourceTree", mock.Anything, &forecast.DeleteResourceTreeInput{
		ResourceArn: ptr.String("fdg-arn-remove"),
	}).Return(&forecast.DeleteResourceTreeOutput{}, nil).Once()

	err := r.Remove(context.TODO())
	a.NoError(err)
	mockSvc.AssertExpectations(t)
}

func Test_Mock_ForecastDatasetGroup_List(t *testing.T) {
	a := assert.New(t)
	tagKey := "fdg-tag"
	tagValue := "fdg-tag-value"
	now := time.Now().UTC().Truncate(time.Second)

	mockSvc := new(mockForecastDatasetGroupClient)

	firstPage := mock.MatchedBy(func(in *forecast.ListDatasetGroupsInput) bool {
		return in.NextToken == nil
	})
	secondPage := mock.MatchedBy(func(in *forecast.ListDatasetGroupsInput) bool {
		return aws.ToString(in.NextToken) == "fdg-page-2"
	})

	page1 := &forecast.ListDatasetGroupsOutput{
		DatasetGroups: []forecasttypes.DatasetGroupSummary{
			{
				DatasetGroupArn:  ptr.String("fdg-arn-0"),
				DatasetGroupName: ptr.String("fdg-name-0"),
				CreationTime:     &now,
			},
		},
		NextToken: ptr.String("fdg-page-2"),
	}
	mockSvc.On("ListDatasetGroups", mock.Anything, firstPage).Return(page1, nil).Once()

	page2 := &forecast.ListDatasetGroupsOutput{
		DatasetGroups: []forecasttypes.DatasetGroupSummary{
			{
				DatasetGroupArn:  ptr.String("fdg-arn-1"),
				DatasetGroupName: ptr.String("fdg-name-1"),
				CreationTime:     &now,
			},
		},
	}
	mockSvc.On("ListDatasetGroups", mock.Anything, secondPage).Return(page2, nil).Once()

	mockSvc.On("ListTagsForResource", mock.Anything, mock.Anything).Return(&forecast.ListTagsForResourceOutput{
		Tags: []forecasttypes.Tag{
			{Key: ptr.String(tagKey), Value: ptr.String(tagValue)},
		},
	}, nil)

	lister := ForecastDatasetGroupLister{mockSvc: mockSvc}

	resources, err := lister.List(context.TODO(), testListerOpts)
	a.NoError(err)
	a.Len(resources, 2)

	r := resources[0].(*ForecastDatasetGroup)
	a.Equal("fdg-arn-0", aws.ToString(r.ARN))
	a.Equal("fdg-name-0", aws.ToString(r.Name))
	a.Equal(now, *r.CreatedAt)
	a.Equal(tagValue, r.Tags[tagKey])

	r = resources[1].(*ForecastDatasetGroup)
	a.Equal("fdg-arn-1", aws.ToString(r.ARN))
	a.Equal("fdg-name-1", aws.ToString(r.Name))
	a.Equal(now, *r.CreatedAt)
	a.Equal(tagValue, r.Tags[tagKey])

	mockSvc.AssertExpectations(t)
}
