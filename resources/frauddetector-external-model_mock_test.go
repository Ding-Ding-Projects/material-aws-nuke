package resources

import (
	"context"
	"testing"

	"github.com/gotidy/ptr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/frauddetector"
	frauddetectortypes "github.com/aws/aws-sdk-go-v2/service/frauddetector/types"
)

type mockFraudDetectorExternalModelClient struct {
	mock.Mock
}

func (m *mockFraudDetectorExternalModelClient) GetExternalModels(ctx context.Context,
	params *frauddetector.GetExternalModelsInput, _ ...func(*frauddetector.Options),
) (*frauddetector.GetExternalModelsOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*frauddetector.GetExternalModelsOutput), args.Error(1)
}

func (m *mockFraudDetectorExternalModelClient) DeleteExternalModel(ctx context.Context,
	params *frauddetector.DeleteExternalModelInput, _ ...func(*frauddetector.Options),
) (*frauddetector.DeleteExternalModelOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*frauddetector.DeleteExternalModelOutput), args.Error(1)
}

func Test_FraudDetectorExternalModel_Properties(t *testing.T) {
	a := assert.New(t)

	r := &FraudDetectorExternalModel{
		Endpoint:  ptr.String("fdem-endpoint"),
		ARN:       ptr.String("fdem-arn"),
		Source:    "fdem-source",
		Status:    "fdem-status",
		CreatedAt: ptr.String("fdem-created-at"),
	}

	props := r.Properties()

	a.Equal("fdem-endpoint", props.Get("Endpoint"))
	a.Equal("fdem-arn", props.Get("ARN"))
	a.Equal("fdem-source", props.Get("Source"))
	a.Equal("fdem-status", props.Get("Status"))
	a.Equal("fdem-created-at", props.Get("CreatedAt"))
}

func Test_FraudDetectorExternalModel_String(t *testing.T) {
	a := assert.New(t)

	r := &FraudDetectorExternalModel{
		Endpoint: ptr.String("fdem-endpoint-string"),
	}

	a.Equal("fdem-endpoint-string", r.String())
}

func Test_Mock_FraudDetectorExternalModel_Remove(t *testing.T) {
	a := assert.New(t)

	mockSvc := new(mockFraudDetectorExternalModelClient)

	r := &FraudDetectorExternalModel{
		svc:      mockSvc,
		Endpoint: ptr.String("fdem-endpoint-remove"),
	}

	mockSvc.On("DeleteExternalModel", mock.Anything, &frauddetector.DeleteExternalModelInput{
		ModelEndpoint: ptr.String("fdem-endpoint-remove"),
	}).Return(&frauddetector.DeleteExternalModelOutput{}, nil).Once()

	err := r.Remove(context.TODO())
	a.NoError(err)
	mockSvc.AssertExpectations(t)
}

func Test_Mock_FraudDetectorExternalModel_List(t *testing.T) {
	a := assert.New(t)

	mockSvc := new(mockFraudDetectorExternalModelClient)

	firstPage := mock.MatchedBy(func(in *frauddetector.GetExternalModelsInput) bool {
		return in.NextToken == nil
	})
	secondPage := mock.MatchedBy(func(in *frauddetector.GetExternalModelsInput) bool {
		return aws.ToString(in.NextToken) == "fdem-page-2"
	})

	page1 := &frauddetector.GetExternalModelsOutput{
		ExternalModels: []frauddetectortypes.ExternalModel{
			{
				ModelEndpoint:       ptr.String("fdem-endpoint-0"),
				Arn:                 ptr.String("fdem-arn-0"),
				ModelSource:         "fdem-source-0",
				ModelEndpointStatus: "fdem-status-0",
				CreatedTime:         ptr.String("fdem-created-at-0"),
			},
		},
		NextToken: ptr.String("fdem-page-2"),
	}
	mockSvc.On("GetExternalModels", mock.Anything, firstPage).Return(page1, nil).Once()

	page2 := &frauddetector.GetExternalModelsOutput{
		ExternalModels: []frauddetectortypes.ExternalModel{
			{
				ModelEndpoint:       ptr.String("fdem-endpoint-1"),
				Arn:                 ptr.String("fdem-arn-1"),
				ModelSource:         "fdem-source-1",
				ModelEndpointStatus: "fdem-status-1",
				CreatedTime:         ptr.String("fdem-created-at-1"),
			},
		},
	}
	mockSvc.On("GetExternalModels", mock.Anything, secondPage).Return(page2, nil).Once()

	lister := FraudDetectorExternalModelLister{mockSvc: mockSvc}

	resources, err := lister.List(context.TODO(), testListerOpts)
	a.NoError(err)
	a.Len(resources, 2)

	r := resources[0].(*FraudDetectorExternalModel)
	a.Equal("fdem-endpoint-0", aws.ToString(r.Endpoint))
	a.Equal("fdem-arn-0", aws.ToString(r.ARN))
	a.Equal("fdem-source-0", r.Source)
	a.Equal("fdem-status-0", r.Status)
	a.Equal("fdem-created-at-0", aws.ToString(r.CreatedAt))

	r = resources[1].(*FraudDetectorExternalModel)
	a.Equal("fdem-endpoint-1", aws.ToString(r.Endpoint))
	a.Equal("fdem-arn-1", aws.ToString(r.ARN))
	a.Equal("fdem-source-1", r.Source)
	a.Equal("fdem-status-1", r.Status)
	a.Equal("fdem-created-at-1", aws.ToString(r.CreatedAt))

	mockSvc.AssertExpectations(t)
}
