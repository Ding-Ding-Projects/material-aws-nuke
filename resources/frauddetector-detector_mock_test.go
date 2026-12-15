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

type mockFraudDetectorDetectorClient struct {
	mock.Mock
}

func (m *mockFraudDetectorDetectorClient) GetDetectors(ctx context.Context,
	params *frauddetector.GetDetectorsInput, _ ...func(*frauddetector.Options),
) (*frauddetector.GetDetectorsOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*frauddetector.GetDetectorsOutput), args.Error(1)
}

func (m *mockFraudDetectorDetectorClient) DeleteDetector(ctx context.Context,
	params *frauddetector.DeleteDetectorInput, _ ...func(*frauddetector.Options),
) (*frauddetector.DeleteDetectorOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*frauddetector.DeleteDetectorOutput), args.Error(1)
}

func Test_FraudDetectorDetector_Properties(t *testing.T) {
	a := assert.New(t)

	r := &FraudDetectorDetector{
		ID:            ptr.String("fdd-id"),
		ARN:           ptr.String("fdd-arn"),
		EventTypeName: ptr.String("fdd-event-type-name"),
		CreatedAt:     ptr.String("fdd-created-at"),
	}

	props := r.Properties()

	a.Equal("fdd-id", props.Get("ID"))
	a.Equal("fdd-arn", props.Get("ARN"))
	a.Equal("fdd-event-type-name", props.Get("EventTypeName"))
	a.Equal("fdd-created-at", props.Get("CreatedAt"))
}

func Test_FraudDetectorDetector_String(t *testing.T) {
	a := assert.New(t)

	r := &FraudDetectorDetector{
		ID: ptr.String("fdd-id-string"),
	}

	a.Equal("fdd-id-string", r.String())
}

func Test_Mock_FraudDetectorDetector_Remove(t *testing.T) {
	a := assert.New(t)

	mockSvc := new(mockFraudDetectorDetectorClient)

	r := &FraudDetectorDetector{
		svc: mockSvc,
		ID:  ptr.String("fdd-id-remove"),
	}

	mockSvc.On("DeleteDetector", mock.Anything, &frauddetector.DeleteDetectorInput{
		DetectorId: ptr.String("fdd-id-remove"),
	}).Return(&frauddetector.DeleteDetectorOutput{}, nil).Once()

	err := r.Remove(context.TODO())
	a.NoError(err)
	mockSvc.AssertExpectations(t)
}

func Test_Mock_FraudDetectorDetector_List(t *testing.T) {
	a := assert.New(t)

	mockSvc := new(mockFraudDetectorDetectorClient)

	firstPage := mock.MatchedBy(func(in *frauddetector.GetDetectorsInput) bool {
		return in.NextToken == nil
	})
	secondPage := mock.MatchedBy(func(in *frauddetector.GetDetectorsInput) bool {
		return aws.ToString(in.NextToken) == "fdd-page-2"
	})

	page1 := &frauddetector.GetDetectorsOutput{
		Detectors: []frauddetectortypes.Detector{
			{
				DetectorId:    ptr.String("fdd-id-0"),
				Arn:           ptr.String("fdd-arn-0"),
				EventTypeName: ptr.String("fdd-event-type-name-0"),
				CreatedTime:   ptr.String("fdd-created-at-0"),
			},
		},
		NextToken: ptr.String("fdd-page-2"),
	}
	mockSvc.On("GetDetectors", mock.Anything, firstPage).Return(page1, nil).Once()

	page2 := &frauddetector.GetDetectorsOutput{
		Detectors: []frauddetectortypes.Detector{
			{
				DetectorId:    ptr.String("fdd-id-1"),
				Arn:           ptr.String("fdd-arn-1"),
				EventTypeName: ptr.String("fdd-event-type-name-1"),
				CreatedTime:   ptr.String("fdd-created-at-1"),
			},
		},
	}
	mockSvc.On("GetDetectors", mock.Anything, secondPage).Return(page2, nil).Once()

	lister := FraudDetectorDetectorLister{mockSvc: mockSvc}

	resources, err := lister.List(context.TODO(), testListerOpts)
	a.NoError(err)
	a.Len(resources, 2)

	r := resources[0].(*FraudDetectorDetector)
	a.Equal("fdd-id-0", aws.ToString(r.ID))
	a.Equal("fdd-arn-0", aws.ToString(r.ARN))
	a.Equal("fdd-event-type-name-0", aws.ToString(r.EventTypeName))
	a.Equal("fdd-created-at-0", aws.ToString(r.CreatedAt))

	r = resources[1].(*FraudDetectorDetector)
	a.Equal("fdd-id-1", aws.ToString(r.ID))
	a.Equal("fdd-arn-1", aws.ToString(r.ARN))
	a.Equal("fdd-event-type-name-1", aws.ToString(r.EventTypeName))
	a.Equal("fdd-created-at-1", aws.ToString(r.CreatedAt))

	mockSvc.AssertExpectations(t)
}
