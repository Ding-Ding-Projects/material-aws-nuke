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

type mockFraudDetectorVariableClient struct {
	mock.Mock
}

func (m *mockFraudDetectorVariableClient) GetVariables(ctx context.Context,
	params *frauddetector.GetVariablesInput, _ ...func(*frauddetector.Options),
) (*frauddetector.GetVariablesOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*frauddetector.GetVariablesOutput), args.Error(1)
}

func (m *mockFraudDetectorVariableClient) DeleteVariable(ctx context.Context,
	params *frauddetector.DeleteVariableInput, _ ...func(*frauddetector.Options),
) (*frauddetector.DeleteVariableOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*frauddetector.DeleteVariableOutput), args.Error(1)
}

func Test_FraudDetectorVariable_Properties(t *testing.T) {
	a := assert.New(t)

	r := &FraudDetectorVariable{
		Name:       ptr.String("fdv-name"),
		ARN:        ptr.String("fdv-arn"),
		DataType:   "fdv-data-type",
		DataSource: "fdv-data-source",
		CreatedAt:  ptr.String("fdv-created-at"),
	}

	props := r.Properties()

	a.Equal("fdv-name", props.Get("Name"))
	a.Equal("fdv-arn", props.Get("ARN"))
	a.Equal("fdv-data-type", props.Get("DataType"))
	a.Equal("fdv-data-source", props.Get("DataSource"))
	a.Equal("fdv-created-at", props.Get("CreatedAt"))
}

func Test_FraudDetectorVariable_String(t *testing.T) {
	a := assert.New(t)

	r := &FraudDetectorVariable{
		Name: ptr.String("fdv-name-string"),
	}

	a.Equal("fdv-name-string", r.String())
}

func Test_Mock_FraudDetectorVariable_Remove(t *testing.T) {
	a := assert.New(t)

	mockSvc := new(mockFraudDetectorVariableClient)

	r := &FraudDetectorVariable{
		svc:  mockSvc,
		Name: ptr.String("fdv-name-remove"),
	}

	mockSvc.On("DeleteVariable", mock.Anything, &frauddetector.DeleteVariableInput{
		Name: ptr.String("fdv-name-remove"),
	}).Return(&frauddetector.DeleteVariableOutput{}, nil).Once()

	err := r.Remove(context.TODO())
	a.NoError(err)
	mockSvc.AssertExpectations(t)
}

func Test_Mock_FraudDetectorVariable_List(t *testing.T) {
	a := assert.New(t)

	mockSvc := new(mockFraudDetectorVariableClient)

	firstPage := mock.MatchedBy(func(in *frauddetector.GetVariablesInput) bool {
		return in.NextToken == nil
	})
	secondPage := mock.MatchedBy(func(in *frauddetector.GetVariablesInput) bool {
		return aws.ToString(in.NextToken) == "fdv-page-2"
	})

	page1 := &frauddetector.GetVariablesOutput{
		Variables: []frauddetectortypes.Variable{
			{
				Name:        ptr.String("fdv-name-0"),
				Arn:         ptr.String("fdv-arn-0"),
				DataType:    "fdv-data-type-0",
				DataSource:  "fdv-data-source-0",
				CreatedTime: ptr.String("fdv-created-at-0"),
			},
		},
		NextToken: ptr.String("fdv-page-2"),
	}
	mockSvc.On("GetVariables", mock.Anything, firstPage).Return(page1, nil).Once()

	page2 := &frauddetector.GetVariablesOutput{
		Variables: []frauddetectortypes.Variable{
			{
				Name:        ptr.String("fdv-name-1"),
				Arn:         ptr.String("fdv-arn-1"),
				DataType:    "fdv-data-type-1",
				DataSource:  "fdv-data-source-1",
				CreatedTime: ptr.String("fdv-created-at-1"),
			},
		},
	}
	mockSvc.On("GetVariables", mock.Anything, secondPage).Return(page2, nil).Once()

	lister := FraudDetectorVariableLister{mockSvc: mockSvc}

	resources, err := lister.List(context.TODO(), testListerOpts)
	a.NoError(err)
	a.Len(resources, 2)

	r := resources[0].(*FraudDetectorVariable)
	a.Equal("fdv-name-0", aws.ToString(r.Name))
	a.Equal("fdv-arn-0", aws.ToString(r.ARN))
	a.Equal("fdv-data-type-0", r.DataType)
	a.Equal("fdv-data-source-0", r.DataSource)
	a.Equal("fdv-created-at-0", aws.ToString(r.CreatedAt))

	r = resources[1].(*FraudDetectorVariable)
	a.Equal("fdv-name-1", aws.ToString(r.Name))
	a.Equal("fdv-arn-1", aws.ToString(r.ARN))
	a.Equal("fdv-data-type-1", r.DataType)
	a.Equal("fdv-data-source-1", r.DataSource)
	a.Equal("fdv-created-at-1", aws.ToString(r.CreatedAt))

	mockSvc.AssertExpectations(t)
}
