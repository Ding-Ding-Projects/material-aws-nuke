package resources

import (
	"context"
	"testing"
	"time"

	"github.com/gotidy/ptr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"github.com/aws/aws-sdk-go-v2/service/auditmanager"
	auditmanagertypes "github.com/aws/aws-sdk-go-v2/service/auditmanager/types"
)

// mockNextPageToken is the pagination token returned by the first page of the mocked list calls.
const mockNextPageToken = "page-2"

type mockAuditManagerAssessmentClient struct {
	mock.Mock
}

func (m *mockAuditManagerAssessmentClient) GetAccountStatus(ctx context.Context, params *auditmanager.GetAccountStatusInput,
	_ ...func(*auditmanager.Options)) (*auditmanager.GetAccountStatusOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*auditmanager.GetAccountStatusOutput), args.Error(1)
}

func (m *mockAuditManagerAssessmentClient) ListAssessments(ctx context.Context, params *auditmanager.ListAssessmentsInput,
	_ ...func(*auditmanager.Options)) (*auditmanager.ListAssessmentsOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*auditmanager.ListAssessmentsOutput), args.Error(1)
}

func (m *mockAuditManagerAssessmentClient) DeleteAssessment(ctx context.Context, params *auditmanager.DeleteAssessmentInput,
	_ ...func(*auditmanager.Options)) (*auditmanager.DeleteAssessmentOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*auditmanager.DeleteAssessmentOutput), args.Error(1)
}

func Test_Mock_AuditManagerAssessment_List(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockAuditManagerAssessmentClient)

	mockSvc.On("GetAccountStatus", mock.Anything, mock.Anything).Return(&auditmanager.GetAccountStatusOutput{
		Status: auditmanagertypes.AccountStatusActive,
	}, nil)

	mockSvc.On("ListAssessments", mock.Anything, mock.MatchedBy(func(in *auditmanager.ListAssessmentsInput) bool {
		return in.NextToken == nil
	})).Return(&auditmanager.ListAssessmentsOutput{
		AssessmentMetadata: []auditmanagertypes.AssessmentMetadataItem{
			{Id: ptr.String("assess-1"), Name: ptr.String("soc2"), Status: auditmanagertypes.AssessmentStatusActive},
		},
		NextToken: ptr.String(mockNextPageToken),
	}, nil).Once()

	mockSvc.On("ListAssessments", mock.Anything, mock.MatchedBy(func(in *auditmanager.ListAssessmentsInput) bool {
		return in.NextToken != nil && *in.NextToken == mockNextPageToken
	})).Return(&auditmanager.ListAssessmentsOutput{
		AssessmentMetadata: []auditmanagertypes.AssessmentMetadataItem{
			{Id: ptr.String("assess-2"), Name: ptr.String("pci"), Status: auditmanagertypes.AssessmentStatusInactive},
		},
	}, nil).Once()

	lister := AuditManagerAssessmentLister{mockSvc: mockSvc}
	resources, err := lister.List(context.TODO(), testListerOpts)
	a.Nil(err)
	a.Len(resources, 2)
	a.Equal("assess-1", *resources[0].(*AuditManagerAssessment).ID)
	a.Equal(string(auditmanagertypes.AssessmentStatusActive), resources[0].(*AuditManagerAssessment).Status)
	a.Equal("pci", resources[1].(*AuditManagerAssessment).String())
	mockSvc.AssertExpectations(t)
}

func Test_Mock_AuditManagerAssessment_List_NotSetUp(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockAuditManagerAssessmentClient)

	mockSvc.On("GetAccountStatus", mock.Anything, mock.Anything).Return(&auditmanager.GetAccountStatusOutput{
		Status: auditmanagertypes.AccountStatusInactive,
	}, nil)

	lister := AuditManagerAssessmentLister{mockSvc: mockSvc}
	resources, err := lister.List(context.TODO(), testListerOpts)
	a.Nil(err)
	a.Empty(resources)
	mockSvc.AssertNotCalled(t, "ListAssessments", mock.Anything, mock.Anything)
}

func Test_Mock_AuditManagerAssessment_Remove(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockAuditManagerAssessmentClient)

	mockSvc.On("DeleteAssessment", mock.Anything, &auditmanager.DeleteAssessmentInput{
		AssessmentId: ptr.String("assess-1"),
	}).Return(&auditmanager.DeleteAssessmentOutput{}, nil)

	r := AuditManagerAssessment{svc: mockSvc, ID: ptr.String("assess-1"), Name: ptr.String("soc2")}
	a.Nil(r.Remove(context.TODO()))
	mockSvc.AssertExpectations(t)
}

func Test_AuditManagerAssessment_Properties(t *testing.T) {
	a := assert.New(t)
	now := time.Now().UTC()

	r := AuditManagerAssessment{
		ID:             ptr.String("assess-1"),
		Name:           ptr.String("soc2"),
		ComplianceType: ptr.String("SOC2"),
		Status:         string(auditmanagertypes.AssessmentStatusActive),
		CreationTime:   &now,
	}

	props := r.Properties()
	a.Equal("assess-1", props.Get("ID"))
	a.Equal("soc2", props.Get("Name"))
	a.Equal("SOC2", props.Get("ComplianceType"))
	a.Equal(string(auditmanagertypes.AssessmentStatusActive), props.Get("Status"))
	a.Equal(now.Format(time.RFC3339), props.Get("CreationTime"))
	a.Equal("soc2", r.String())
}
