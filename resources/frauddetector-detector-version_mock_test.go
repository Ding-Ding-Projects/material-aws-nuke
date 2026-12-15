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

type mockFraudDetectorDetectorVersionClient struct {
	mock.Mock
}

func (m *mockFraudDetectorDetectorVersionClient) GetDetectors(ctx context.Context,
	params *frauddetector.GetDetectorsInput, _ ...func(*frauddetector.Options),
) (*frauddetector.GetDetectorsOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*frauddetector.GetDetectorsOutput), args.Error(1)
}

func (m *mockFraudDetectorDetectorVersionClient) DescribeDetector(ctx context.Context,
	params *frauddetector.DescribeDetectorInput, _ ...func(*frauddetector.Options),
) (*frauddetector.DescribeDetectorOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*frauddetector.DescribeDetectorOutput), args.Error(1)
}

func (m *mockFraudDetectorDetectorVersionClient) UpdateDetectorVersionStatus(ctx context.Context,
	params *frauddetector.UpdateDetectorVersionStatusInput, _ ...func(*frauddetector.Options),
) (*frauddetector.UpdateDetectorVersionStatusOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*frauddetector.UpdateDetectorVersionStatusOutput), args.Error(1)
}

func (m *mockFraudDetectorDetectorVersionClient) DeleteDetectorVersion(ctx context.Context,
	params *frauddetector.DeleteDetectorVersionInput, _ ...func(*frauddetector.Options),
) (*frauddetector.DeleteDetectorVersionOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*frauddetector.DeleteDetectorVersionOutput), args.Error(1)
}

func Test_FraudDetectorDetectorVersion_Properties(t *testing.T) {
	a := assert.New(t)

	r := &FraudDetectorDetectorVersion{
		DetectorID:    ptr.String("fddv-detector-id"),
		VersionID:     ptr.String("fddv-version-id"),
		Status:        "fddv-status",
		LastUpdatedAt: ptr.String("fddv-last-updated-at"),
	}

	props := r.Properties()

	a.Equal("fddv-detector-id", props.Get("DetectorID"))
	a.Equal("fddv-version-id", props.Get("VersionID"))
	a.Equal("fddv-status", props.Get("Status"))
	a.Equal("fddv-last-updated-at", props.Get("LastUpdatedAt"))
}

func Test_FraudDetectorDetectorVersion_String(t *testing.T) {
	a := assert.New(t)

	r := &FraudDetectorDetectorVersion{
		DetectorID: ptr.String("fddv-detector-id-string"),
		VersionID:  ptr.String("fddv-version-id-string"),
	}

	a.Equal("fddv-detector-id-string:fddv-version-id-string", r.String())
}

func Test_Mock_FraudDetectorDetectorVersion_Remove_Active(t *testing.T) {
	a := assert.New(t)

	mockSvc := new(mockFraudDetectorDetectorVersionClient)

	r := &FraudDetectorDetectorVersion{
		svc:        mockSvc,
		DetectorID: ptr.String("detector-1"),
		VersionID:  ptr.String("1"),
		Status:     string(frauddetectortypes.DetectorVersionStatusActive),
	}

	mockSvc.On("UpdateDetectorVersionStatus", mock.Anything, &frauddetector.UpdateDetectorVersionStatusInput{
		DetectorId:        ptr.String("detector-1"),
		DetectorVersionId: ptr.String("1"),
		Status:            frauddetectortypes.DetectorVersionStatusInactive,
	}).Return(&frauddetector.UpdateDetectorVersionStatusOutput{}, nil).Once()

	mockSvc.On("DeleteDetectorVersion", mock.Anything, &frauddetector.DeleteDetectorVersionInput{
		DetectorId:        ptr.String("detector-1"),
		DetectorVersionId: ptr.String("1"),
	}).Return(&frauddetector.DeleteDetectorVersionOutput{}, nil).Once()

	err := r.Remove(context.TODO())
	a.NoError(err)
	a.Equal(string(frauddetectortypes.DetectorVersionStatusInactive), r.Status)
	mockSvc.AssertExpectations(t)
}

func Test_Mock_FraudDetectorDetectorVersion_Remove_Draft(t *testing.T) {
	a := assert.New(t)

	mockSvc := new(mockFraudDetectorDetectorVersionClient)

	r := &FraudDetectorDetectorVersion{
		svc:        mockSvc,
		DetectorID: ptr.String("detector-1"),
		VersionID:  ptr.String("2"),
		Status:     string(frauddetectortypes.DetectorVersionStatusDraft),
	}

	mockSvc.On("DeleteDetectorVersion", mock.Anything, &frauddetector.DeleteDetectorVersionInput{
		DetectorId:        ptr.String("detector-1"),
		DetectorVersionId: ptr.String("2"),
	}).Return(&frauddetector.DeleteDetectorVersionOutput{}, nil).Once()

	err := r.Remove(context.TODO())
	a.NoError(err)
	mockSvc.AssertNotCalled(t, "UpdateDetectorVersionStatus", mock.Anything, mock.Anything)
	mockSvc.AssertExpectations(t)
}

func Test_Mock_FraudDetectorDetectorVersion_List(t *testing.T) {
	a := assert.New(t)
	parentID := "fddv-parent"

	mockSvc := new(mockFraudDetectorDetectorVersionClient)

	mockSvc.On("GetDetectors", mock.Anything, mock.Anything).Return(&frauddetector.GetDetectorsOutput{
		Detectors: []frauddetectortypes.Detector{
			{DetectorId: ptr.String(parentID)},
		},
	}, nil).Once()

	firstPage := mock.MatchedBy(func(in *frauddetector.DescribeDetectorInput) bool {
		return in.NextToken == nil && aws.ToString(in.DetectorId) == parentID
	})
	secondPage := mock.MatchedBy(func(in *frauddetector.DescribeDetectorInput) bool {
		return aws.ToString(in.NextToken) == "fddv-page-2" && aws.ToString(in.DetectorId) == parentID
	})

	page1 := &frauddetector.DescribeDetectorOutput{
		DetectorVersionSummaries: []frauddetectortypes.DetectorVersionSummary{
			{
				DetectorVersionId: ptr.String("fddv-version-id-0"),
				Status:            "fddv-status-0",
				LastUpdatedTime:   ptr.String("fddv-last-updated-at-0"),
			},
		},
		NextToken: ptr.String("fddv-page-2"),
	}
	mockSvc.On("DescribeDetector", mock.Anything, firstPage).Return(page1, nil).Once()

	page2 := &frauddetector.DescribeDetectorOutput{
		DetectorVersionSummaries: []frauddetectortypes.DetectorVersionSummary{
			{
				DetectorVersionId: ptr.String("fddv-version-id-1"),
				Status:            "fddv-status-1",
				LastUpdatedTime:   ptr.String("fddv-last-updated-at-1"),
			},
		},
	}
	mockSvc.On("DescribeDetector", mock.Anything, secondPage).Return(page2, nil).Once()

	lister := FraudDetectorDetectorVersionLister{mockSvc: mockSvc}

	resources, err := lister.List(context.TODO(), testListerOpts)
	a.NoError(err)
	a.Len(resources, 2)

	r := resources[0].(*FraudDetectorDetectorVersion)
	a.Equal("fddv-version-id-0", aws.ToString(r.VersionID))
	a.Equal("fddv-status-0", r.Status)
	a.Equal("fddv-last-updated-at-0", aws.ToString(r.LastUpdatedAt))
	a.Equal(parentID, aws.ToString(r.DetectorID))

	r = resources[1].(*FraudDetectorDetectorVersion)
	a.Equal("fddv-version-id-1", aws.ToString(r.VersionID))
	a.Equal("fddv-status-1", r.Status)
	a.Equal("fddv-last-updated-at-1", aws.ToString(r.LastUpdatedAt))
	a.Equal(parentID, aws.ToString(r.DetectorID))

	mockSvc.AssertExpectations(t)
}
