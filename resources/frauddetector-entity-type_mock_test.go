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

type mockFraudDetectorEntityTypeClient struct {
	mock.Mock
}

func (m *mockFraudDetectorEntityTypeClient) GetEntityTypes(ctx context.Context,
	params *frauddetector.GetEntityTypesInput, _ ...func(*frauddetector.Options),
) (*frauddetector.GetEntityTypesOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*frauddetector.GetEntityTypesOutput), args.Error(1)
}

func (m *mockFraudDetectorEntityTypeClient) DeleteEntityType(ctx context.Context,
	params *frauddetector.DeleteEntityTypeInput, _ ...func(*frauddetector.Options),
) (*frauddetector.DeleteEntityTypeOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*frauddetector.DeleteEntityTypeOutput), args.Error(1)
}

func Test_FraudDetectorEntityType_Properties(t *testing.T) {
	a := assert.New(t)

	r := &FraudDetectorEntityType{
		Name:      ptr.String("fdet2-name"),
		ARN:       ptr.String("fdet2-arn"),
		CreatedAt: ptr.String("fdet2-created-at"),
	}

	props := r.Properties()

	a.Equal("fdet2-name", props.Get("Name"))
	a.Equal("fdet2-arn", props.Get("ARN"))
	a.Equal("fdet2-created-at", props.Get("CreatedAt"))
}

func Test_FraudDetectorEntityType_String(t *testing.T) {
	a := assert.New(t)

	r := &FraudDetectorEntityType{
		Name: ptr.String("fdet2-name-string"),
	}

	a.Equal("fdet2-name-string", r.String())
}

func Test_Mock_FraudDetectorEntityType_Remove(t *testing.T) {
	a := assert.New(t)

	mockSvc := new(mockFraudDetectorEntityTypeClient)

	r := &FraudDetectorEntityType{
		svc:  mockSvc,
		Name: ptr.String("fdet2-name-remove"),
	}

	mockSvc.On("DeleteEntityType", mock.Anything, &frauddetector.DeleteEntityTypeInput{
		Name: ptr.String("fdet2-name-remove"),
	}).Return(&frauddetector.DeleteEntityTypeOutput{}, nil).Once()

	err := r.Remove(context.TODO())
	a.NoError(err)
	mockSvc.AssertExpectations(t)
}

func Test_Mock_FraudDetectorEntityType_List(t *testing.T) {
	a := assert.New(t)

	mockSvc := new(mockFraudDetectorEntityTypeClient)

	firstPage := mock.MatchedBy(func(in *frauddetector.GetEntityTypesInput) bool {
		return in.NextToken == nil
	})
	secondPage := mock.MatchedBy(func(in *frauddetector.GetEntityTypesInput) bool {
		return aws.ToString(in.NextToken) == "fdet2-page-2"
	})

	page1 := &frauddetector.GetEntityTypesOutput{
		EntityTypes: []frauddetectortypes.EntityType{
			{
				Name:        ptr.String("fdet2-name-0"),
				Arn:         ptr.String("fdet2-arn-0"),
				CreatedTime: ptr.String("fdet2-created-at-0"),
			},
		},
		NextToken: ptr.String("fdet2-page-2"),
	}
	mockSvc.On("GetEntityTypes", mock.Anything, firstPage).Return(page1, nil).Once()

	page2 := &frauddetector.GetEntityTypesOutput{
		EntityTypes: []frauddetectortypes.EntityType{
			{
				Name:        ptr.String("fdet2-name-1"),
				Arn:         ptr.String("fdet2-arn-1"),
				CreatedTime: ptr.String("fdet2-created-at-1"),
			},
		},
	}
	mockSvc.On("GetEntityTypes", mock.Anything, secondPage).Return(page2, nil).Once()

	lister := FraudDetectorEntityTypeLister{mockSvc: mockSvc}

	resources, err := lister.List(context.TODO(), testListerOpts)
	a.NoError(err)
	a.Len(resources, 2)

	r := resources[0].(*FraudDetectorEntityType)
	a.Equal("fdet2-name-0", aws.ToString(r.Name))
	a.Equal("fdet2-arn-0", aws.ToString(r.ARN))
	a.Equal("fdet2-created-at-0", aws.ToString(r.CreatedAt))

	r = resources[1].(*FraudDetectorEntityType)
	a.Equal("fdet2-name-1", aws.ToString(r.Name))
	a.Equal("fdet2-arn-1", aws.ToString(r.ARN))
	a.Equal("fdet2-created-at-1", aws.ToString(r.CreatedAt))

	mockSvc.AssertExpectations(t)
}
