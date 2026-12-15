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

type mockFraudDetectorLabelClient struct {
	mock.Mock
}

func (m *mockFraudDetectorLabelClient) GetLabels(ctx context.Context,
	params *frauddetector.GetLabelsInput, _ ...func(*frauddetector.Options),
) (*frauddetector.GetLabelsOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*frauddetector.GetLabelsOutput), args.Error(1)
}

func (m *mockFraudDetectorLabelClient) DeleteLabel(ctx context.Context,
	params *frauddetector.DeleteLabelInput, _ ...func(*frauddetector.Options),
) (*frauddetector.DeleteLabelOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*frauddetector.DeleteLabelOutput), args.Error(1)
}

func Test_FraudDetectorLabel_Properties(t *testing.T) {
	a := assert.New(t)

	r := &FraudDetectorLabel{
		Name:      ptr.String("fdl-name"),
		ARN:       ptr.String("fdl-arn"),
		CreatedAt: ptr.String("fdl-created-at"),
	}

	props := r.Properties()

	a.Equal("fdl-name", props.Get("Name"))
	a.Equal("fdl-arn", props.Get("ARN"))
	a.Equal("fdl-created-at", props.Get("CreatedAt"))
}

func Test_FraudDetectorLabel_String(t *testing.T) {
	a := assert.New(t)

	r := &FraudDetectorLabel{
		Name: ptr.String("fdl-name-string"),
	}

	a.Equal("fdl-name-string", r.String())
}

func Test_Mock_FraudDetectorLabel_Remove(t *testing.T) {
	a := assert.New(t)

	mockSvc := new(mockFraudDetectorLabelClient)

	r := &FraudDetectorLabel{
		svc:  mockSvc,
		Name: ptr.String("fdl-name-remove"),
	}

	mockSvc.On("DeleteLabel", mock.Anything, &frauddetector.DeleteLabelInput{
		Name: ptr.String("fdl-name-remove"),
	}).Return(&frauddetector.DeleteLabelOutput{}, nil).Once()

	err := r.Remove(context.TODO())
	a.NoError(err)
	mockSvc.AssertExpectations(t)
}

func Test_Mock_FraudDetectorLabel_List(t *testing.T) {
	a := assert.New(t)

	mockSvc := new(mockFraudDetectorLabelClient)

	firstPage := mock.MatchedBy(func(in *frauddetector.GetLabelsInput) bool {
		return in.NextToken == nil
	})
	secondPage := mock.MatchedBy(func(in *frauddetector.GetLabelsInput) bool {
		return aws.ToString(in.NextToken) == "fdl-page-2"
	})

	page1 := &frauddetector.GetLabelsOutput{
		Labels: []frauddetectortypes.Label{
			{
				Name:        ptr.String("fdl-name-0"),
				Arn:         ptr.String("fdl-arn-0"),
				CreatedTime: ptr.String("fdl-created-at-0"),
			},
		},
		NextToken: ptr.String("fdl-page-2"),
	}
	mockSvc.On("GetLabels", mock.Anything, firstPage).Return(page1, nil).Once()

	page2 := &frauddetector.GetLabelsOutput{
		Labels: []frauddetectortypes.Label{
			{
				Name:        ptr.String("fdl-name-1"),
				Arn:         ptr.String("fdl-arn-1"),
				CreatedTime: ptr.String("fdl-created-at-1"),
			},
		},
	}
	mockSvc.On("GetLabels", mock.Anything, secondPage).Return(page2, nil).Once()

	lister := FraudDetectorLabelLister{mockSvc: mockSvc}

	resources, err := lister.List(context.TODO(), testListerOpts)
	a.NoError(err)
	a.Len(resources, 2)

	r := resources[0].(*FraudDetectorLabel)
	a.Equal("fdl-name-0", aws.ToString(r.Name))
	a.Equal("fdl-arn-0", aws.ToString(r.ARN))
	a.Equal("fdl-created-at-0", aws.ToString(r.CreatedAt))

	r = resources[1].(*FraudDetectorLabel)
	a.Equal("fdl-name-1", aws.ToString(r.Name))
	a.Equal("fdl-arn-1", aws.ToString(r.ARN))
	a.Equal("fdl-created-at-1", aws.ToString(r.CreatedAt))

	mockSvc.AssertExpectations(t)
}
