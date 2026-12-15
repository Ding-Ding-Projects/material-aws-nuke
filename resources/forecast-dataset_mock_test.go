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

type mockForecastDatasetClient struct {
	mock.Mock
}

func (m *mockForecastDatasetClient) ListDatasets(ctx context.Context,
	params *forecast.ListDatasetsInput, _ ...func(*forecast.Options),
) (*forecast.ListDatasetsOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*forecast.ListDatasetsOutput), args.Error(1)
}

func (m *mockForecastDatasetClient) ListTagsForResource(ctx context.Context,
	params *forecast.ListTagsForResourceInput, _ ...func(*forecast.Options),
) (*forecast.ListTagsForResourceOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*forecast.ListTagsForResourceOutput), args.Error(1)
}

func (m *mockForecastDatasetClient) DeleteResourceTree(ctx context.Context,
	params *forecast.DeleteResourceTreeInput, _ ...func(*forecast.Options),
) (*forecast.DeleteResourceTreeOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*forecast.DeleteResourceTreeOutput), args.Error(1)
}

func Test_ForecastDataset_Properties(t *testing.T) {
	a := assert.New(t)
	now := time.Now().UTC().Truncate(time.Second)

	r := &ForecastDataset{
		ARN:       ptr.String("fd-arn"),
		Name:      ptr.String("fd-name"),
		Type:      "fd-type",
		Domain:    "fd-domain",
		CreatedAt: &now,
		Tags:      map[string]string{"fd-tag": "fd-tag-value"},
	}

	props := r.Properties()

	a.Equal("fd-arn", props.Get("ARN"))
	a.Equal("fd-name", props.Get("Name"))
	a.Equal("fd-type", props.Get("Type"))
	a.Equal("fd-domain", props.Get("Domain"))
	a.Equal(now.Format(time.RFC3339), props.Get("CreatedAt"))
	a.Equal("fd-tag-value", props.Get("tag:fd-tag"))
}

func Test_ForecastDataset_String(t *testing.T) {
	a := assert.New(t)

	r := &ForecastDataset{
		Name: ptr.String("fd-name-string"),
	}

	a.Equal("fd-name-string", r.String())
}

func Test_Mock_ForecastDataset_Remove(t *testing.T) {
	a := assert.New(t)

	mockSvc := new(mockForecastDatasetClient)

	r := &ForecastDataset{
		svc: mockSvc,
		ARN: ptr.String("fd-arn-remove"),
	}

	mockSvc.On("DeleteResourceTree", mock.Anything, &forecast.DeleteResourceTreeInput{
		ResourceArn: ptr.String("fd-arn-remove"),
	}).Return(&forecast.DeleteResourceTreeOutput{}, nil).Once()

	err := r.Remove(context.TODO())
	a.NoError(err)
	mockSvc.AssertExpectations(t)
}

func Test_Mock_ForecastDataset_List(t *testing.T) {
	a := assert.New(t)
	tagKey := "fd-tag"
	tagValue := "fd-tag-value"
	now := time.Now().UTC().Truncate(time.Second)

	mockSvc := new(mockForecastDatasetClient)

	firstPage := mock.MatchedBy(func(in *forecast.ListDatasetsInput) bool {
		return in.NextToken == nil
	})
	secondPage := mock.MatchedBy(func(in *forecast.ListDatasetsInput) bool {
		return aws.ToString(in.NextToken) == "fd-page-2"
	})

	page1 := &forecast.ListDatasetsOutput{
		Datasets: []forecasttypes.DatasetSummary{
			{
				DatasetArn:   ptr.String("fd-arn-0"),
				DatasetName:  ptr.String("fd-name-0"),
				DatasetType:  "fd-type-0",
				Domain:       "fd-domain-0",
				CreationTime: &now,
			},
		},
		NextToken: ptr.String("fd-page-2"),
	}
	mockSvc.On("ListDatasets", mock.Anything, firstPage).Return(page1, nil).Once()

	page2 := &forecast.ListDatasetsOutput{
		Datasets: []forecasttypes.DatasetSummary{
			{
				DatasetArn:   ptr.String("fd-arn-1"),
				DatasetName:  ptr.String("fd-name-1"),
				DatasetType:  "fd-type-1",
				Domain:       "fd-domain-1",
				CreationTime: &now,
			},
		},
	}
	mockSvc.On("ListDatasets", mock.Anything, secondPage).Return(page2, nil).Once()

	mockSvc.On("ListTagsForResource", mock.Anything, mock.Anything).Return(&forecast.ListTagsForResourceOutput{
		Tags: []forecasttypes.Tag{
			{Key: ptr.String(tagKey), Value: ptr.String(tagValue)},
		},
	}, nil)

	lister := ForecastDatasetLister{mockSvc: mockSvc}

	resources, err := lister.List(context.TODO(), testListerOpts)
	a.NoError(err)
	a.Len(resources, 2)

	r := resources[0].(*ForecastDataset)
	a.Equal("fd-arn-0", aws.ToString(r.ARN))
	a.Equal("fd-name-0", aws.ToString(r.Name))
	a.Equal("fd-type-0", r.Type)
	a.Equal("fd-domain-0", r.Domain)
	a.Equal(now, *r.CreatedAt)
	a.Equal(tagValue, r.Tags[tagKey])

	r = resources[1].(*ForecastDataset)
	a.Equal("fd-arn-1", aws.ToString(r.ARN))
	a.Equal("fd-name-1", aws.ToString(r.Name))
	a.Equal("fd-type-1", r.Type)
	a.Equal("fd-domain-1", r.Domain)
	a.Equal(now, *r.CreatedAt)
	a.Equal(tagValue, r.Tags[tagKey])

	mockSvc.AssertExpectations(t)
}
