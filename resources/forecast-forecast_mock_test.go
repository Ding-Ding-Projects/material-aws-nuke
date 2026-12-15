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

type mockForecastForecastClient struct {
	mock.Mock
}

func (m *mockForecastForecastClient) ListForecasts(ctx context.Context,
	params *forecast.ListForecastsInput, _ ...func(*forecast.Options),
) (*forecast.ListForecastsOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*forecast.ListForecastsOutput), args.Error(1)
}

func (m *mockForecastForecastClient) ListTagsForResource(ctx context.Context,
	params *forecast.ListTagsForResourceInput, _ ...func(*forecast.Options),
) (*forecast.ListTagsForResourceOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*forecast.ListTagsForResourceOutput), args.Error(1)
}

func (m *mockForecastForecastClient) DeleteResourceTree(ctx context.Context,
	params *forecast.DeleteResourceTreeInput, _ ...func(*forecast.Options),
) (*forecast.DeleteResourceTreeOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*forecast.DeleteResourceTreeOutput), args.Error(1)
}

func Test_ForecastForecast_Properties(t *testing.T) {
	a := assert.New(t)
	now := time.Now().UTC().Truncate(time.Second)

	r := &ForecastForecast{
		ARN:          ptr.String("ff-arn"),
		Name:         ptr.String("ff-name"),
		Status:       ptr.String("ff-status"),
		PredictorARN: ptr.String("ff-predictor-arn"),
		CreatedAt:    &now,
		Tags:         map[string]string{"ff-tag": "ff-tag-value"},
	}

	props := r.Properties()

	a.Equal("ff-arn", props.Get("ARN"))
	a.Equal("ff-name", props.Get("Name"))
	a.Equal("ff-status", props.Get("Status"))
	a.Equal("ff-predictor-arn", props.Get("PredictorARN"))
	a.Equal(now.Format(time.RFC3339), props.Get("CreatedAt"))
	a.Equal("ff-tag-value", props.Get("tag:ff-tag"))
}

func Test_ForecastForecast_String(t *testing.T) {
	a := assert.New(t)

	r := &ForecastForecast{
		Name: ptr.String("ff-name-string"),
	}

	a.Equal("ff-name-string", r.String())
}

func Test_Mock_ForecastForecast_Remove(t *testing.T) {
	a := assert.New(t)

	mockSvc := new(mockForecastForecastClient)

	r := &ForecastForecast{
		svc: mockSvc,
		ARN: ptr.String("ff-arn-remove"),
	}

	mockSvc.On("DeleteResourceTree", mock.Anything, &forecast.DeleteResourceTreeInput{
		ResourceArn: ptr.String("ff-arn-remove"),
	}).Return(&forecast.DeleteResourceTreeOutput{}, nil).Once()

	err := r.Remove(context.TODO())
	a.NoError(err)
	mockSvc.AssertExpectations(t)
}

func Test_Mock_ForecastForecast_List(t *testing.T) {
	a := assert.New(t)
	tagKey := "ff-tag"
	tagValue := "ff-tag-value"
	now := time.Now().UTC().Truncate(time.Second)

	mockSvc := new(mockForecastForecastClient)

	firstPage := mock.MatchedBy(func(in *forecast.ListForecastsInput) bool {
		return in.NextToken == nil
	})
	secondPage := mock.MatchedBy(func(in *forecast.ListForecastsInput) bool {
		return aws.ToString(in.NextToken) == "ff-page-2"
	})

	page1 := &forecast.ListForecastsOutput{
		Forecasts: []forecasttypes.ForecastSummary{
			{
				ForecastArn:  ptr.String("ff-arn-0"),
				ForecastName: ptr.String("ff-name-0"),
				Status:       ptr.String("ff-status-0"),
				PredictorArn: ptr.String("ff-predictor-arn-0"),
				CreationTime: &now,
			},
		},
		NextToken: ptr.String("ff-page-2"),
	}
	mockSvc.On("ListForecasts", mock.Anything, firstPage).Return(page1, nil).Once()

	page2 := &forecast.ListForecastsOutput{
		Forecasts: []forecasttypes.ForecastSummary{
			{
				ForecastArn:  ptr.String("ff-arn-1"),
				ForecastName: ptr.String("ff-name-1"),
				Status:       ptr.String("ff-status-1"),
				PredictorArn: ptr.String("ff-predictor-arn-1"),
				CreationTime: &now,
			},
		},
	}
	mockSvc.On("ListForecasts", mock.Anything, secondPage).Return(page2, nil).Once()

	mockSvc.On("ListTagsForResource", mock.Anything, mock.Anything).Return(&forecast.ListTagsForResourceOutput{
		Tags: []forecasttypes.Tag{
			{Key: ptr.String(tagKey), Value: ptr.String(tagValue)},
		},
	}, nil)

	lister := ForecastForecastLister{mockSvc: mockSvc}

	resources, err := lister.List(context.TODO(), testListerOpts)
	a.NoError(err)
	a.Len(resources, 2)

	r := resources[0].(*ForecastForecast)
	a.Equal("ff-arn-0", aws.ToString(r.ARN))
	a.Equal("ff-name-0", aws.ToString(r.Name))
	a.Equal("ff-status-0", aws.ToString(r.Status))
	a.Equal("ff-predictor-arn-0", aws.ToString(r.PredictorARN))
	a.Equal(now, *r.CreatedAt)
	a.Equal(tagValue, r.Tags[tagKey])

	r = resources[1].(*ForecastForecast)
	a.Equal("ff-arn-1", aws.ToString(r.ARN))
	a.Equal("ff-name-1", aws.ToString(r.Name))
	a.Equal("ff-status-1", aws.ToString(r.Status))
	a.Equal("ff-predictor-arn-1", aws.ToString(r.PredictorARN))
	a.Equal(now, *r.CreatedAt)
	a.Equal(tagValue, r.Tags[tagKey])

	mockSvc.AssertExpectations(t)
}
