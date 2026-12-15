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

type mockFraudDetectorModelVersionClient struct {
	mock.Mock
}

func (m *mockFraudDetectorModelVersionClient) DescribeModelVersions(ctx context.Context,
	params *frauddetector.DescribeModelVersionsInput, _ ...func(*frauddetector.Options),
) (*frauddetector.DescribeModelVersionsOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*frauddetector.DescribeModelVersionsOutput), args.Error(1)
}

func (m *mockFraudDetectorModelVersionClient) UpdateModelVersionStatus(ctx context.Context,
	params *frauddetector.UpdateModelVersionStatusInput, _ ...func(*frauddetector.Options),
) (*frauddetector.UpdateModelVersionStatusOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*frauddetector.UpdateModelVersionStatusOutput), args.Error(1)
}

func (m *mockFraudDetectorModelVersionClient) DeleteModelVersion(ctx context.Context,
	params *frauddetector.DeleteModelVersionInput, _ ...func(*frauddetector.Options),
) (*frauddetector.DeleteModelVersionOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*frauddetector.DeleteModelVersionOutput), args.Error(1)
}

func Test_FraudDetectorModelVersion_Properties(t *testing.T) {
	a := assert.New(t)

	r := &FraudDetectorModelVersion{
		ModelID:       ptr.String("fdmv-model-id"),
		ModelType:     "fdmv-model-type",
		VersionNumber: ptr.String("fdmv-version-number"),
		ARN:           ptr.String("fdmv-arn"),
		Status:        ptr.String("fdmv-status"),
		CreatedAt:     ptr.String("fdmv-created-at"),
	}

	props := r.Properties()

	a.Equal("fdmv-model-id", props.Get("ModelID"))
	a.Equal("fdmv-model-type", props.Get("ModelType"))
	a.Equal("fdmv-version-number", props.Get("VersionNumber"))
	a.Equal("fdmv-arn", props.Get("ARN"))
	a.Equal("fdmv-status", props.Get("Status"))
	a.Equal("fdmv-created-at", props.Get("CreatedAt"))
}

func Test_FraudDetectorModelVersion_String(t *testing.T) {
	a := assert.New(t)

	r := &FraudDetectorModelVersion{
		ModelID:       ptr.String("fdmv-model-id-string"),
		VersionNumber: ptr.String("fdmv-version-number-string"),
	}

	a.Equal("fdmv-model-id-string:fdmv-version-number-string", r.String())
}

func Test_Mock_FraudDetectorModelVersion_Remove_Active(t *testing.T) {
	a := assert.New(t)

	mockSvc := new(mockFraudDetectorModelVersionClient)

	r := &FraudDetectorModelVersion{
		svc:           mockSvc,
		ModelID:       ptr.String("model-1"),
		ModelType:     string(frauddetectortypes.ModelTypeEnumOnlineFraudInsights),
		VersionNumber: ptr.String("1.0"),
		Status:        ptr.String(string(frauddetectortypes.ModelVersionStatusActive)),
	}

	mockSvc.On("UpdateModelVersionStatus", mock.Anything, &frauddetector.UpdateModelVersionStatusInput{
		ModelId:            ptr.String("model-1"),
		ModelType:          frauddetectortypes.ModelTypeEnumOnlineFraudInsights,
		ModelVersionNumber: ptr.String("1.0"),
		Status:             frauddetectortypes.ModelVersionStatusInactive,
	}).Return(&frauddetector.UpdateModelVersionStatusOutput{}, nil).Once()

	mockSvc.On("DeleteModelVersion", mock.Anything, &frauddetector.DeleteModelVersionInput{
		ModelId:            ptr.String("model-1"),
		ModelType:          frauddetectortypes.ModelTypeEnumOnlineFraudInsights,
		ModelVersionNumber: ptr.String("1.0"),
	}).Return(&frauddetector.DeleteModelVersionOutput{}, nil).Once()

	err := r.Remove(context.TODO())
	a.NoError(err)
	a.Equal(string(frauddetectortypes.ModelVersionStatusInactive), aws.ToString(r.Status))
	mockSvc.AssertExpectations(t)
}

func Test_Mock_FraudDetectorModelVersion_Remove_Inactive(t *testing.T) {
	a := assert.New(t)

	mockSvc := new(mockFraudDetectorModelVersionClient)

	r := &FraudDetectorModelVersion{
		svc:           mockSvc,
		ModelID:       ptr.String("model-1"),
		ModelType:     string(frauddetectortypes.ModelTypeEnumOnlineFraudInsights),
		VersionNumber: ptr.String("2.0"),
		Status:        ptr.String(string(frauddetectortypes.ModelVersionStatusInactive)),
	}

	mockSvc.On("DeleteModelVersion", mock.Anything, &frauddetector.DeleteModelVersionInput{
		ModelId:            ptr.String("model-1"),
		ModelType:          frauddetectortypes.ModelTypeEnumOnlineFraudInsights,
		ModelVersionNumber: ptr.String("2.0"),
	}).Return(&frauddetector.DeleteModelVersionOutput{}, nil).Once()

	err := r.Remove(context.TODO())
	a.NoError(err)
	mockSvc.AssertNotCalled(t, "UpdateModelVersionStatus", mock.Anything, mock.Anything)
	mockSvc.AssertExpectations(t)
}

func Test_Mock_FraudDetectorModelVersion_List(t *testing.T) {
	a := assert.New(t)

	mockSvc := new(mockFraudDetectorModelVersionClient)

	firstPage := mock.MatchedBy(func(in *frauddetector.DescribeModelVersionsInput) bool {
		return in.NextToken == nil
	})
	secondPage := mock.MatchedBy(func(in *frauddetector.DescribeModelVersionsInput) bool {
		return aws.ToString(in.NextToken) == "fdmv-page-2"
	})

	page1 := &frauddetector.DescribeModelVersionsOutput{
		ModelVersionDetails: []frauddetectortypes.ModelVersionDetail{
			{
				ModelId:            ptr.String("fdmv-model-id-0"),
				ModelType:          "fdmv-model-type-0",
				ModelVersionNumber: ptr.String("fdmv-version-number-0"),
				Arn:                ptr.String("fdmv-arn-0"),
				Status:             ptr.String("fdmv-status-0"),
				CreatedTime:        ptr.String("fdmv-created-at-0"),
			},
		},
		NextToken: ptr.String("fdmv-page-2"),
	}
	mockSvc.On("DescribeModelVersions", mock.Anything, firstPage).Return(page1, nil).Once()

	page2 := &frauddetector.DescribeModelVersionsOutput{
		ModelVersionDetails: []frauddetectortypes.ModelVersionDetail{
			{
				ModelId:            ptr.String("fdmv-model-id-1"),
				ModelType:          "fdmv-model-type-1",
				ModelVersionNumber: ptr.String("fdmv-version-number-1"),
				Arn:                ptr.String("fdmv-arn-1"),
				Status:             ptr.String("fdmv-status-1"),
				CreatedTime:        ptr.String("fdmv-created-at-1"),
			},
		},
	}
	mockSvc.On("DescribeModelVersions", mock.Anything, secondPage).Return(page2, nil).Once()

	lister := FraudDetectorModelVersionLister{mockSvc: mockSvc}

	resources, err := lister.List(context.TODO(), testListerOpts)
	a.NoError(err)
	a.Len(resources, 2)

	r := resources[0].(*FraudDetectorModelVersion)
	a.Equal("fdmv-model-id-0", aws.ToString(r.ModelID))
	a.Equal("fdmv-model-type-0", r.ModelType)
	a.Equal("fdmv-version-number-0", aws.ToString(r.VersionNumber))
	a.Equal("fdmv-arn-0", aws.ToString(r.ARN))
	a.Equal("fdmv-status-0", aws.ToString(r.Status))
	a.Equal("fdmv-created-at-0", aws.ToString(r.CreatedAt))

	r = resources[1].(*FraudDetectorModelVersion)
	a.Equal("fdmv-model-id-1", aws.ToString(r.ModelID))
	a.Equal("fdmv-model-type-1", r.ModelType)
	a.Equal("fdmv-version-number-1", aws.ToString(r.VersionNumber))
	a.Equal("fdmv-arn-1", aws.ToString(r.ARN))
	a.Equal("fdmv-status-1", aws.ToString(r.Status))
	a.Equal("fdmv-created-at-1", aws.ToString(r.CreatedAt))

	mockSvc.AssertExpectations(t)
}
