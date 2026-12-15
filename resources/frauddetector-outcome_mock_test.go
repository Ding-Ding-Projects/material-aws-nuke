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

type mockFraudDetectorOutcomeClient struct {
	mock.Mock
}

func (m *mockFraudDetectorOutcomeClient) GetOutcomes(ctx context.Context,
	params *frauddetector.GetOutcomesInput, _ ...func(*frauddetector.Options),
) (*frauddetector.GetOutcomesOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*frauddetector.GetOutcomesOutput), args.Error(1)
}

func (m *mockFraudDetectorOutcomeClient) DeleteOutcome(ctx context.Context,
	params *frauddetector.DeleteOutcomeInput, _ ...func(*frauddetector.Options),
) (*frauddetector.DeleteOutcomeOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*frauddetector.DeleteOutcomeOutput), args.Error(1)
}

func Test_FraudDetectorOutcome_Properties(t *testing.T) {
	a := assert.New(t)

	r := &FraudDetectorOutcome{
		Name:      ptr.String("fdo-name"),
		ARN:       ptr.String("fdo-arn"),
		CreatedAt: ptr.String("fdo-created-at"),
	}

	props := r.Properties()

	a.Equal("fdo-name", props.Get("Name"))
	a.Equal("fdo-arn", props.Get("ARN"))
	a.Equal("fdo-created-at", props.Get("CreatedAt"))
}

func Test_FraudDetectorOutcome_String(t *testing.T) {
	a := assert.New(t)

	r := &FraudDetectorOutcome{
		Name: ptr.String("fdo-name-string"),
	}

	a.Equal("fdo-name-string", r.String())
}

func Test_Mock_FraudDetectorOutcome_Remove(t *testing.T) {
	a := assert.New(t)

	mockSvc := new(mockFraudDetectorOutcomeClient)

	r := &FraudDetectorOutcome{
		svc:  mockSvc,
		Name: ptr.String("fdo-name-remove"),
	}

	mockSvc.On("DeleteOutcome", mock.Anything, &frauddetector.DeleteOutcomeInput{
		Name: ptr.String("fdo-name-remove"),
	}).Return(&frauddetector.DeleteOutcomeOutput{}, nil).Once()

	err := r.Remove(context.TODO())
	a.NoError(err)
	mockSvc.AssertExpectations(t)
}

func Test_Mock_FraudDetectorOutcome_List(t *testing.T) {
	a := assert.New(t)

	mockSvc := new(mockFraudDetectorOutcomeClient)

	firstPage := mock.MatchedBy(func(in *frauddetector.GetOutcomesInput) bool {
		return in.NextToken == nil
	})
	secondPage := mock.MatchedBy(func(in *frauddetector.GetOutcomesInput) bool {
		return aws.ToString(in.NextToken) == "fdo-page-2"
	})

	page1 := &frauddetector.GetOutcomesOutput{
		Outcomes: []frauddetectortypes.Outcome{
			{
				Name:        ptr.String("fdo-name-0"),
				Arn:         ptr.String("fdo-arn-0"),
				CreatedTime: ptr.String("fdo-created-at-0"),
			},
		},
		NextToken: ptr.String("fdo-page-2"),
	}
	mockSvc.On("GetOutcomes", mock.Anything, firstPage).Return(page1, nil).Once()

	page2 := &frauddetector.GetOutcomesOutput{
		Outcomes: []frauddetectortypes.Outcome{
			{
				Name:        ptr.String("fdo-name-1"),
				Arn:         ptr.String("fdo-arn-1"),
				CreatedTime: ptr.String("fdo-created-at-1"),
			},
		},
	}
	mockSvc.On("GetOutcomes", mock.Anything, secondPage).Return(page2, nil).Once()

	lister := FraudDetectorOutcomeLister{mockSvc: mockSvc}

	resources, err := lister.List(context.TODO(), testListerOpts)
	a.NoError(err)
	a.Len(resources, 2)

	r := resources[0].(*FraudDetectorOutcome)
	a.Equal("fdo-name-0", aws.ToString(r.Name))
	a.Equal("fdo-arn-0", aws.ToString(r.ARN))
	a.Equal("fdo-created-at-0", aws.ToString(r.CreatedAt))

	r = resources[1].(*FraudDetectorOutcome)
	a.Equal("fdo-name-1", aws.ToString(r.Name))
	a.Equal("fdo-arn-1", aws.ToString(r.ARN))
	a.Equal("fdo-created-at-1", aws.ToString(r.CreatedAt))

	mockSvc.AssertExpectations(t)
}
