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

type mockFraudDetectorEventTypeClient struct {
	mock.Mock
}

func (m *mockFraudDetectorEventTypeClient) GetEventTypes(ctx context.Context,
	params *frauddetector.GetEventTypesInput, _ ...func(*frauddetector.Options),
) (*frauddetector.GetEventTypesOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*frauddetector.GetEventTypesOutput), args.Error(1)
}

func (m *mockFraudDetectorEventTypeClient) DeleteEventType(ctx context.Context,
	params *frauddetector.DeleteEventTypeInput, _ ...func(*frauddetector.Options),
) (*frauddetector.DeleteEventTypeOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*frauddetector.DeleteEventTypeOutput), args.Error(1)
}

func Test_FraudDetectorEventType_Properties(t *testing.T) {
	a := assert.New(t)

	r := &FraudDetectorEventType{
		Name:      ptr.String("fdet-name"),
		ARN:       ptr.String("fdet-arn"),
		CreatedAt: ptr.String("fdet-created-at"),
	}

	props := r.Properties()

	a.Equal("fdet-name", props.Get("Name"))
	a.Equal("fdet-arn", props.Get("ARN"))
	a.Equal("fdet-created-at", props.Get("CreatedAt"))
}

func Test_FraudDetectorEventType_String(t *testing.T) {
	a := assert.New(t)

	r := &FraudDetectorEventType{
		Name: ptr.String("fdet-name-string"),
	}

	a.Equal("fdet-name-string", r.String())
}

func Test_Mock_FraudDetectorEventType_Remove(t *testing.T) {
	a := assert.New(t)

	mockSvc := new(mockFraudDetectorEventTypeClient)

	r := &FraudDetectorEventType{
		svc:  mockSvc,
		Name: ptr.String("fdet-name-remove"),
	}

	mockSvc.On("DeleteEventType", mock.Anything, &frauddetector.DeleteEventTypeInput{
		Name: ptr.String("fdet-name-remove"),
	}).Return(&frauddetector.DeleteEventTypeOutput{}, nil).Once()

	err := r.Remove(context.TODO())
	a.NoError(err)
	mockSvc.AssertExpectations(t)
}

func Test_Mock_FraudDetectorEventType_List(t *testing.T) {
	a := assert.New(t)

	mockSvc := new(mockFraudDetectorEventTypeClient)

	firstPage := mock.MatchedBy(func(in *frauddetector.GetEventTypesInput) bool {
		return in.NextToken == nil
	})
	secondPage := mock.MatchedBy(func(in *frauddetector.GetEventTypesInput) bool {
		return aws.ToString(in.NextToken) == "fdet-page-2"
	})

	page1 := &frauddetector.GetEventTypesOutput{
		EventTypes: []frauddetectortypes.EventType{
			{
				Name:        ptr.String("fdet-name-0"),
				Arn:         ptr.String("fdet-arn-0"),
				CreatedTime: ptr.String("fdet-created-at-0"),
			},
		},
		NextToken: ptr.String("fdet-page-2"),
	}
	mockSvc.On("GetEventTypes", mock.Anything, firstPage).Return(page1, nil).Once()

	page2 := &frauddetector.GetEventTypesOutput{
		EventTypes: []frauddetectortypes.EventType{
			{
				Name:        ptr.String("fdet-name-1"),
				Arn:         ptr.String("fdet-arn-1"),
				CreatedTime: ptr.String("fdet-created-at-1"),
			},
		},
	}
	mockSvc.On("GetEventTypes", mock.Anything, secondPage).Return(page2, nil).Once()

	lister := FraudDetectorEventTypeLister{mockSvc: mockSvc}

	resources, err := lister.List(context.TODO(), testListerOpts)
	a.NoError(err)
	a.Len(resources, 2)

	r := resources[0].(*FraudDetectorEventType)
	a.Equal("fdet-name-0", aws.ToString(r.Name))
	a.Equal("fdet-arn-0", aws.ToString(r.ARN))
	a.Equal("fdet-created-at-0", aws.ToString(r.CreatedAt))

	r = resources[1].(*FraudDetectorEventType)
	a.Equal("fdet-name-1", aws.ToString(r.Name))
	a.Equal("fdet-arn-1", aws.ToString(r.ARN))
	a.Equal("fdet-created-at-1", aws.ToString(r.CreatedAt))

	mockSvc.AssertExpectations(t)
}
