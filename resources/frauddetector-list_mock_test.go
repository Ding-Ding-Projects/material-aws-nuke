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

type mockFraudDetectorListClient struct {
	mock.Mock
}

func (m *mockFraudDetectorListClient) GetListsMetadata(ctx context.Context,
	params *frauddetector.GetListsMetadataInput, _ ...func(*frauddetector.Options),
) (*frauddetector.GetListsMetadataOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*frauddetector.GetListsMetadataOutput), args.Error(1)
}

func (m *mockFraudDetectorListClient) DeleteList(ctx context.Context,
	params *frauddetector.DeleteListInput, _ ...func(*frauddetector.Options),
) (*frauddetector.DeleteListOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*frauddetector.DeleteListOutput), args.Error(1)
}

func Test_FraudDetectorList_Properties(t *testing.T) {
	a := assert.New(t)

	r := &FraudDetectorList{
		Name:         ptr.String("fdl2-name"),
		ARN:          ptr.String("fdl2-arn"),
		VariableType: ptr.String("fdl2-variable-type"),
		CreatedAt:    ptr.String("fdl2-created-at"),
	}

	props := r.Properties()

	a.Equal("fdl2-name", props.Get("Name"))
	a.Equal("fdl2-arn", props.Get("ARN"))
	a.Equal("fdl2-variable-type", props.Get("VariableType"))
	a.Equal("fdl2-created-at", props.Get("CreatedAt"))
}

func Test_FraudDetectorList_String(t *testing.T) {
	a := assert.New(t)

	r := &FraudDetectorList{
		Name: ptr.String("fdl2-name-string"),
	}

	a.Equal("fdl2-name-string", r.String())
}

func Test_Mock_FraudDetectorList_Remove(t *testing.T) {
	a := assert.New(t)

	mockSvc := new(mockFraudDetectorListClient)

	r := &FraudDetectorList{
		svc:  mockSvc,
		Name: ptr.String("fdl2-name-remove"),
	}

	mockSvc.On("DeleteList", mock.Anything, &frauddetector.DeleteListInput{
		Name: ptr.String("fdl2-name-remove"),
	}).Return(&frauddetector.DeleteListOutput{}, nil).Once()

	err := r.Remove(context.TODO())
	a.NoError(err)
	mockSvc.AssertExpectations(t)
}

func Test_Mock_FraudDetectorList_List(t *testing.T) {
	a := assert.New(t)

	mockSvc := new(mockFraudDetectorListClient)

	firstPage := mock.MatchedBy(func(in *frauddetector.GetListsMetadataInput) bool {
		return in.NextToken == nil
	})
	secondPage := mock.MatchedBy(func(in *frauddetector.GetListsMetadataInput) bool {
		return aws.ToString(in.NextToken) == "fdl2-page-2"
	})

	page1 := &frauddetector.GetListsMetadataOutput{
		Lists: []frauddetectortypes.AllowDenyList{
			{
				Name:         ptr.String("fdl2-name-0"),
				Arn:          ptr.String("fdl2-arn-0"),
				VariableType: ptr.String("fdl2-variable-type-0"),
				CreatedTime:  ptr.String("fdl2-created-at-0"),
			},
		},
		NextToken: ptr.String("fdl2-page-2"),
	}
	mockSvc.On("GetListsMetadata", mock.Anything, firstPage).Return(page1, nil).Once()

	page2 := &frauddetector.GetListsMetadataOutput{
		Lists: []frauddetectortypes.AllowDenyList{
			{
				Name:         ptr.String("fdl2-name-1"),
				Arn:          ptr.String("fdl2-arn-1"),
				VariableType: ptr.String("fdl2-variable-type-1"),
				CreatedTime:  ptr.String("fdl2-created-at-1"),
			},
		},
	}
	mockSvc.On("GetListsMetadata", mock.Anything, secondPage).Return(page2, nil).Once()

	lister := FraudDetectorListLister{mockSvc: mockSvc}

	resources, err := lister.List(context.TODO(), testListerOpts)
	a.NoError(err)
	a.Len(resources, 2)

	r := resources[0].(*FraudDetectorList)
	a.Equal("fdl2-name-0", aws.ToString(r.Name))
	a.Equal("fdl2-arn-0", aws.ToString(r.ARN))
	a.Equal("fdl2-variable-type-0", aws.ToString(r.VariableType))
	a.Equal("fdl2-created-at-0", aws.ToString(r.CreatedAt))

	r = resources[1].(*FraudDetectorList)
	a.Equal("fdl2-name-1", aws.ToString(r.Name))
	a.Equal("fdl2-arn-1", aws.ToString(r.ARN))
	a.Equal("fdl2-variable-type-1", aws.ToString(r.VariableType))
	a.Equal("fdl2-created-at-1", aws.ToString(r.CreatedAt))

	mockSvc.AssertExpectations(t)
}
