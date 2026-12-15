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

type mockForecastPredictorClient struct {
	mock.Mock
}

func (m *mockForecastPredictorClient) ListPredictors(ctx context.Context,
	params *forecast.ListPredictorsInput, _ ...func(*forecast.Options),
) (*forecast.ListPredictorsOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*forecast.ListPredictorsOutput), args.Error(1)
}

func (m *mockForecastPredictorClient) ListTagsForResource(ctx context.Context,
	params *forecast.ListTagsForResourceInput, _ ...func(*forecast.Options),
) (*forecast.ListTagsForResourceOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*forecast.ListTagsForResourceOutput), args.Error(1)
}

func (m *mockForecastPredictorClient) DeleteResourceTree(ctx context.Context,
	params *forecast.DeleteResourceTreeInput, _ ...func(*forecast.Options),
) (*forecast.DeleteResourceTreeOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*forecast.DeleteResourceTreeOutput), args.Error(1)
}

func Test_ForecastPredictor_Properties(t *testing.T) {
	a := assert.New(t)
	now := time.Now().UTC().Truncate(time.Second)

	r := &ForecastPredictor{
		ARN:             ptr.String("fp-arn"),
		Name:            ptr.String("fp-name"),
		Status:          ptr.String("fp-status"),
		IsAutoPredictor: ptr.Bool(true),
		DatasetGroupARN: ptr.String("fp-dataset-group-arn"),
		CreatedAt:       &now,
		Tags:            map[string]string{"fp-tag": "fp-tag-value"},
	}

	props := r.Properties()

	a.Equal("fp-arn", props.Get("ARN"))
	a.Equal("fp-name", props.Get("Name"))
	a.Equal("fp-status", props.Get("Status"))
	a.Equal("true", props.Get("IsAutoPredictor"))
	a.Equal("fp-dataset-group-arn", props.Get("DatasetGroupARN"))
	a.Equal(now.Format(time.RFC3339), props.Get("CreatedAt"))
	a.Equal("fp-tag-value", props.Get("tag:fp-tag"))
}

func Test_ForecastPredictor_String(t *testing.T) {
	a := assert.New(t)

	r := &ForecastPredictor{
		Name: ptr.String("fp-name-string"),
	}

	a.Equal("fp-name-string", r.String())
}

func Test_Mock_ForecastPredictor_Remove(t *testing.T) {
	a := assert.New(t)

	mockSvc := new(mockForecastPredictorClient)

	r := &ForecastPredictor{
		svc: mockSvc,
		ARN: ptr.String("fp-arn-remove"),
	}

	mockSvc.On("DeleteResourceTree", mock.Anything, &forecast.DeleteResourceTreeInput{
		ResourceArn: ptr.String("fp-arn-remove"),
	}).Return(&forecast.DeleteResourceTreeOutput{}, nil).Once()

	err := r.Remove(context.TODO())
	a.NoError(err)
	mockSvc.AssertExpectations(t)
}

func Test_Mock_ForecastPredictor_List(t *testing.T) {
	a := assert.New(t)
	tagKey := "fp-tag"
	tagValue := "fp-tag-value"
	now := time.Now().UTC().Truncate(time.Second)

	mockSvc := new(mockForecastPredictorClient)

	firstPage := mock.MatchedBy(func(in *forecast.ListPredictorsInput) bool {
		return in.NextToken == nil
	})
	secondPage := mock.MatchedBy(func(in *forecast.ListPredictorsInput) bool {
		return aws.ToString(in.NextToken) == "fp-page-2"
	})

	page1 := &forecast.ListPredictorsOutput{
		Predictors: []forecasttypes.PredictorSummary{
			{
				PredictorArn:    ptr.String("fp-arn-0"),
				PredictorName:   ptr.String("fp-name-0"),
				Status:          ptr.String("fp-status-0"),
				IsAutoPredictor: ptr.Bool(true),
				DatasetGroupArn: ptr.String("fp-dataset-group-arn-0"),
				CreationTime:    &now,
			},
		},
		NextToken: ptr.String("fp-page-2"),
	}
	mockSvc.On("ListPredictors", mock.Anything, firstPage).Return(page1, nil).Once()

	page2 := &forecast.ListPredictorsOutput{
		Predictors: []forecasttypes.PredictorSummary{
			{
				PredictorArn:    ptr.String("fp-arn-1"),
				PredictorName:   ptr.String("fp-name-1"),
				Status:          ptr.String("fp-status-1"),
				IsAutoPredictor: ptr.Bool(true),
				DatasetGroupArn: ptr.String("fp-dataset-group-arn-1"),
				CreationTime:    &now,
			},
		},
	}
	mockSvc.On("ListPredictors", mock.Anything, secondPage).Return(page2, nil).Once()

	mockSvc.On("ListTagsForResource", mock.Anything, mock.Anything).Return(&forecast.ListTagsForResourceOutput{
		Tags: []forecasttypes.Tag{
			{Key: ptr.String(tagKey), Value: ptr.String(tagValue)},
		},
	}, nil)

	lister := ForecastPredictorLister{mockSvc: mockSvc}

	resources, err := lister.List(context.TODO(), testListerOpts)
	a.NoError(err)
	a.Len(resources, 2)

	r := resources[0].(*ForecastPredictor)
	a.Equal("fp-arn-0", aws.ToString(r.ARN))
	a.Equal("fp-name-0", aws.ToString(r.Name))
	a.Equal("fp-status-0", aws.ToString(r.Status))
	a.True(*r.IsAutoPredictor)
	a.Equal("fp-dataset-group-arn-0", aws.ToString(r.DatasetGroupARN))
	a.Equal(now, *r.CreatedAt)
	a.Equal(tagValue, r.Tags[tagKey])

	r = resources[1].(*ForecastPredictor)
	a.Equal("fp-arn-1", aws.ToString(r.ARN))
	a.Equal("fp-name-1", aws.ToString(r.Name))
	a.Equal("fp-status-1", aws.ToString(r.Status))
	a.True(*r.IsAutoPredictor)
	a.Equal("fp-dataset-group-arn-1", aws.ToString(r.DatasetGroupARN))
	a.Equal(now, *r.CreatedAt)
	a.Equal(tagValue, r.Tags[tagKey])

	mockSvc.AssertExpectations(t)
}
