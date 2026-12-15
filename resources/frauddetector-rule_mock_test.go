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

type mockFraudDetectorRuleClient struct {
	mock.Mock
}

func (m *mockFraudDetectorRuleClient) GetDetectors(ctx context.Context,
	params *frauddetector.GetDetectorsInput, _ ...func(*frauddetector.Options),
) (*frauddetector.GetDetectorsOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*frauddetector.GetDetectorsOutput), args.Error(1)
}

func (m *mockFraudDetectorRuleClient) GetRules(ctx context.Context,
	params *frauddetector.GetRulesInput, _ ...func(*frauddetector.Options),
) (*frauddetector.GetRulesOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*frauddetector.GetRulesOutput), args.Error(1)
}

func (m *mockFraudDetectorRuleClient) DeleteRule(ctx context.Context,
	params *frauddetector.DeleteRuleInput, _ ...func(*frauddetector.Options),
) (*frauddetector.DeleteRuleOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*frauddetector.DeleteRuleOutput), args.Error(1)
}

func Test_FraudDetectorRule_Properties(t *testing.T) {
	a := assert.New(t)

	r := &FraudDetectorRule{
		DetectorID:  ptr.String("fdr-detector-id"),
		RuleID:      ptr.String("fdr-rule-id"),
		RuleVersion: ptr.String("fdr-rule-version"),
		ARN:         ptr.String("fdr-arn"),
		CreatedAt:   ptr.String("fdr-created-at"),
	}

	props := r.Properties()

	a.Equal("fdr-detector-id", props.Get("DetectorID"))
	a.Equal("fdr-rule-id", props.Get("RuleID"))
	a.Equal("fdr-rule-version", props.Get("RuleVersion"))
	a.Equal("fdr-arn", props.Get("ARN"))
	a.Equal("fdr-created-at", props.Get("CreatedAt"))
}

func Test_FraudDetectorRule_String(t *testing.T) {
	a := assert.New(t)

	r := &FraudDetectorRule{
		DetectorID:  ptr.String("fdr-detector-id-string"),
		RuleID:      ptr.String("fdr-rule-id-string"),
		RuleVersion: ptr.String("fdr-rule-version-string"),
	}

	a.Equal("fdr-detector-id-string:fdr-rule-id-string:fdr-rule-version-string", r.String())
}

func Test_Mock_FraudDetectorRule_Remove(t *testing.T) {
	a := assert.New(t)

	mockSvc := new(mockFraudDetectorRuleClient)

	r := &FraudDetectorRule{
		svc:         mockSvc,
		DetectorID:  ptr.String("fdr-detector-id-remove"),
		RuleID:      ptr.String("fdr-rule-id-remove"),
		RuleVersion: ptr.String("fdr-rule-version-remove"),
	}

	mockSvc.On("DeleteRule", mock.Anything, &frauddetector.DeleteRuleInput{
		Rule: &frauddetectortypes.Rule{
			DetectorId:  ptr.String("fdr-detector-id-remove"),
			RuleId:      ptr.String("fdr-rule-id-remove"),
			RuleVersion: ptr.String("fdr-rule-version-remove"),
		},
	}).Return(&frauddetector.DeleteRuleOutput{}, nil).Once()

	err := r.Remove(context.TODO())
	a.NoError(err)
	mockSvc.AssertExpectations(t)
}

func Test_Mock_FraudDetectorRule_List(t *testing.T) {
	a := assert.New(t)
	parentID := "fdr-parent"

	mockSvc := new(mockFraudDetectorRuleClient)

	mockSvc.On("GetDetectors", mock.Anything, mock.Anything).Return(&frauddetector.GetDetectorsOutput{
		Detectors: []frauddetectortypes.Detector{
			{DetectorId: ptr.String(parentID)},
		},
	}, nil).Once()

	firstPage := mock.MatchedBy(func(in *frauddetector.GetRulesInput) bool {
		return in.NextToken == nil && aws.ToString(in.DetectorId) == parentID
	})
	secondPage := mock.MatchedBy(func(in *frauddetector.GetRulesInput) bool {
		return aws.ToString(in.NextToken) == "fdr-page-2" && aws.ToString(in.DetectorId) == parentID
	})

	page1 := &frauddetector.GetRulesOutput{
		RuleDetails: []frauddetectortypes.RuleDetail{
			{
				DetectorId:  ptr.String("fdr-detector-id-0"),
				RuleId:      ptr.String("fdr-rule-id-0"),
				RuleVersion: ptr.String("fdr-rule-version-0"),
				Arn:         ptr.String("fdr-arn-0"),
				CreatedTime: ptr.String("fdr-created-at-0"),
			},
		},
		NextToken: ptr.String("fdr-page-2"),
	}
	mockSvc.On("GetRules", mock.Anything, firstPage).Return(page1, nil).Once()

	page2 := &frauddetector.GetRulesOutput{
		RuleDetails: []frauddetectortypes.RuleDetail{
			{
				DetectorId:  ptr.String("fdr-detector-id-1"),
				RuleId:      ptr.String("fdr-rule-id-1"),
				RuleVersion: ptr.String("fdr-rule-version-1"),
				Arn:         ptr.String("fdr-arn-1"),
				CreatedTime: ptr.String("fdr-created-at-1"),
			},
		},
	}
	mockSvc.On("GetRules", mock.Anything, secondPage).Return(page2, nil).Once()

	lister := FraudDetectorRuleLister{mockSvc: mockSvc}

	resources, err := lister.List(context.TODO(), testListerOpts)
	a.NoError(err)
	a.Len(resources, 2)

	r := resources[0].(*FraudDetectorRule)
	a.Equal("fdr-detector-id-0", aws.ToString(r.DetectorID))
	a.Equal("fdr-rule-id-0", aws.ToString(r.RuleID))
	a.Equal("fdr-rule-version-0", aws.ToString(r.RuleVersion))
	a.Equal("fdr-arn-0", aws.ToString(r.ARN))
	a.Equal("fdr-created-at-0", aws.ToString(r.CreatedAt))

	r = resources[1].(*FraudDetectorRule)
	a.Equal("fdr-detector-id-1", aws.ToString(r.DetectorID))
	a.Equal("fdr-rule-id-1", aws.ToString(r.RuleID))
	a.Equal("fdr-rule-version-1", aws.ToString(r.RuleVersion))
	a.Equal("fdr-arn-1", aws.ToString(r.ARN))
	a.Equal("fdr-created-at-1", aws.ToString(r.CreatedAt))

	mockSvc.AssertExpectations(t)
}
