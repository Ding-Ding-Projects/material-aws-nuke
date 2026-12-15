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

type mockFraudDetectorModelClient struct {
	mock.Mock
}

func (m *mockFraudDetectorModelClient) GetModels(ctx context.Context,
	params *frauddetector.GetModelsInput, _ ...func(*frauddetector.Options),
) (*frauddetector.GetModelsOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*frauddetector.GetModelsOutput), args.Error(1)
}

func (m *mockFraudDetectorModelClient) DeleteModel(ctx context.Context,
	params *frauddetector.DeleteModelInput, _ ...func(*frauddetector.Options),
) (*frauddetector.DeleteModelOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*frauddetector.DeleteModelOutput), args.Error(1)
}

func Test_FraudDetectorModel_Properties(t *testing.T) {
	a := assert.New(t)

	r := &FraudDetectorModel{
		ID:            ptr.String("fdm-id"),
		Type:          "fdm-type",
		ARN:           ptr.String("fdm-arn"),
		EventTypeName: ptr.String("fdm-event-type-name"),
		CreatedAt:     ptr.String("fdm-created-at"),
	}

	props := r.Properties()

	a.Equal("fdm-id", props.Get("ID"))
	a.Equal("fdm-type", props.Get("Type"))
	a.Equal("fdm-arn", props.Get("ARN"))
	a.Equal("fdm-event-type-name", props.Get("EventTypeName"))
	a.Equal("fdm-created-at", props.Get("CreatedAt"))
}

func Test_FraudDetectorModel_String(t *testing.T) {
	a := assert.New(t)

	r := &FraudDetectorModel{
		ID: ptr.String("fdm-id-string"),
	}

	a.Equal("fdm-id-string", r.String())
}

func Test_Mock_FraudDetectorModel_Remove(t *testing.T) {
	a := assert.New(t)

	mockSvc := new(mockFraudDetectorModelClient)

	r := &FraudDetectorModel{
		svc:  mockSvc,
		ID:   ptr.String("fdm-id-remove"),
		Type: "fdm-type-remove",
	}

	mockSvc.On("DeleteModel", mock.Anything, &frauddetector.DeleteModelInput{
		ModelId:   ptr.String("fdm-id-remove"),
		ModelType: frauddetectortypes.ModelTypeEnum("fdm-type-remove"),
	}).Return(&frauddetector.DeleteModelOutput{}, nil).Once()

	err := r.Remove(context.TODO())
	a.NoError(err)
	mockSvc.AssertExpectations(t)
}

func Test_Mock_FraudDetectorModel_List(t *testing.T) {
	a := assert.New(t)

	mockSvc := new(mockFraudDetectorModelClient)

	firstPage := mock.MatchedBy(func(in *frauddetector.GetModelsInput) bool {
		return in.NextToken == nil
	})
	secondPage := mock.MatchedBy(func(in *frauddetector.GetModelsInput) bool {
		return aws.ToString(in.NextToken) == "fdm-page-2"
	})

	page1 := &frauddetector.GetModelsOutput{
		Models: []frauddetectortypes.Model{
			{
				ModelId:       ptr.String("fdm-id-0"),
				ModelType:     "fdm-type-0",
				Arn:           ptr.String("fdm-arn-0"),
				EventTypeName: ptr.String("fdm-event-type-name-0"),
				CreatedTime:   ptr.String("fdm-created-at-0"),
			},
		},
		NextToken: ptr.String("fdm-page-2"),
	}
	mockSvc.On("GetModels", mock.Anything, firstPage).Return(page1, nil).Once()

	page2 := &frauddetector.GetModelsOutput{
		Models: []frauddetectortypes.Model{
			{
				ModelId:       ptr.String("fdm-id-1"),
				ModelType:     "fdm-type-1",
				Arn:           ptr.String("fdm-arn-1"),
				EventTypeName: ptr.String("fdm-event-type-name-1"),
				CreatedTime:   ptr.String("fdm-created-at-1"),
			},
		},
	}
	mockSvc.On("GetModels", mock.Anything, secondPage).Return(page2, nil).Once()

	lister := FraudDetectorModelLister{mockSvc: mockSvc}

	resources, err := lister.List(context.TODO(), testListerOpts)
	a.NoError(err)
	a.Len(resources, 2)

	r := resources[0].(*FraudDetectorModel)
	a.Equal("fdm-id-0", aws.ToString(r.ID))
	a.Equal("fdm-type-0", r.Type)
	a.Equal("fdm-arn-0", aws.ToString(r.ARN))
	a.Equal("fdm-event-type-name-0", aws.ToString(r.EventTypeName))
	a.Equal("fdm-created-at-0", aws.ToString(r.CreatedAt))

	r = resources[1].(*FraudDetectorModel)
	a.Equal("fdm-id-1", aws.ToString(r.ID))
	a.Equal("fdm-type-1", r.Type)
	a.Equal("fdm-arn-1", aws.ToString(r.ARN))
	a.Equal("fdm-event-type-name-1", aws.ToString(r.EventTypeName))
	a.Equal("fdm-created-at-1", aws.ToString(r.CreatedAt))

	mockSvc.AssertExpectations(t)
}
