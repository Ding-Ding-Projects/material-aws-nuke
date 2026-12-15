package resources

import (
	"context"
	"testing"

	"github.com/gotidy/ptr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"github.com/aws/aws-sdk-go-v2/service/auditmanager"
	auditmanagertypes "github.com/aws/aws-sdk-go-v2/service/auditmanager/types"
)

type mockAuditManagerFrameworkClient struct {
	mock.Mock
}

func (m *mockAuditManagerFrameworkClient) GetAccountStatus(ctx context.Context, params *auditmanager.GetAccountStatusInput,
	_ ...func(*auditmanager.Options)) (*auditmanager.GetAccountStatusOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*auditmanager.GetAccountStatusOutput), args.Error(1)
}

func (m *mockAuditManagerFrameworkClient) ListAssessmentFrameworks(ctx context.Context,
	params *auditmanager.ListAssessmentFrameworksInput,
	_ ...func(*auditmanager.Options)) (*auditmanager.ListAssessmentFrameworksOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*auditmanager.ListAssessmentFrameworksOutput), args.Error(1)
}

func (m *mockAuditManagerFrameworkClient) DeleteAssessmentFramework(ctx context.Context,
	params *auditmanager.DeleteAssessmentFrameworkInput,
	_ ...func(*auditmanager.Options)) (*auditmanager.DeleteAssessmentFrameworkOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*auditmanager.DeleteAssessmentFrameworkOutput), args.Error(1)
}

func Test_Mock_AuditManagerFramework_List(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockAuditManagerFrameworkClient)

	mockSvc.On("GetAccountStatus", mock.Anything, mock.Anything).Return(&auditmanager.GetAccountStatusOutput{
		Status: auditmanagertypes.AccountStatusActive,
	}, nil)

	mockSvc.On("ListAssessmentFrameworks", mock.Anything, mock.MatchedBy(func(in *auditmanager.ListAssessmentFrameworksInput) bool {
		return in.NextToken == nil && in.FrameworkType == auditmanagertypes.FrameworkTypeCustom
	})).Return(&auditmanager.ListAssessmentFrameworksOutput{
		FrameworkMetadataList: []auditmanagertypes.AssessmentFrameworkMetadata{
			{Id: ptr.String("fw-1"), Name: ptr.String("custom-one"), Type: auditmanagertypes.FrameworkTypeCustom},
		},
		NextToken: ptr.String(mockNextPageToken),
	}, nil).Once()

	mockSvc.On("ListAssessmentFrameworks", mock.Anything, mock.MatchedBy(func(in *auditmanager.ListAssessmentFrameworksInput) bool {
		return in.NextToken != nil && *in.NextToken == mockNextPageToken && in.FrameworkType == auditmanagertypes.FrameworkTypeCustom
	})).Return(&auditmanager.ListAssessmentFrameworksOutput{
		FrameworkMetadataList: []auditmanagertypes.AssessmentFrameworkMetadata{
			{Id: ptr.String("fw-2"), Name: ptr.String("custom-two"), Type: auditmanagertypes.FrameworkTypeCustom},
		},
	}, nil).Once()

	lister := AuditManagerFrameworkLister{mockSvc: mockSvc}
	resources, err := lister.List(context.TODO(), testListerOpts)
	a.Nil(err)
	a.Len(resources, 2)
	a.Equal("fw-1", *resources[0].(*AuditManagerFramework).ID)
	a.Equal("custom-two", resources[1].(*AuditManagerFramework).String())
	mockSvc.AssertExpectations(t)
}

func Test_Mock_AuditManagerFramework_Remove(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockAuditManagerFrameworkClient)

	mockSvc.On("DeleteAssessmentFramework", mock.Anything, &auditmanager.DeleteAssessmentFrameworkInput{
		FrameworkId: ptr.String("fw-1"),
	}).Return(&auditmanager.DeleteAssessmentFrameworkOutput{}, nil)

	r := AuditManagerFramework{svc: mockSvc, ID: ptr.String("fw-1")}
	a.Nil(r.Remove(context.TODO()))
	mockSvc.AssertExpectations(t)
}

func Test_AuditManagerFramework_Filter(t *testing.T) {
	a := assert.New(t)

	custom := AuditManagerFramework{Name: ptr.String("custom"), Type: string(auditmanagertypes.FrameworkTypeCustom)}
	a.Nil(custom.Filter())

	standard := AuditManagerFramework{Name: ptr.String("AWS Foundational"), Type: "Standard"}
	a.NotNil(standard.Filter())
}

func Test_AuditManagerFramework_Properties(t *testing.T) {
	a := assert.New(t)

	r := AuditManagerFramework{
		ID:             ptr.String("fw-1"),
		Name:           ptr.String("custom-one"),
		ARN:            ptr.String("arn:aws:auditmanager:us-east-1:123456789012:assessmentFramework/fw-1"),
		Type:           string(auditmanagertypes.FrameworkTypeCustom),
		ComplianceType: ptr.String("internal"),
	}

	props := r.Properties()
	a.Equal("fw-1", props.Get("ID"))
	a.Equal("custom-one", props.Get("Name"))
	a.Equal("arn:aws:auditmanager:us-east-1:123456789012:assessmentFramework/fw-1", props.Get("ARN"))
	a.Equal(string(auditmanagertypes.FrameworkTypeCustom), props.Get("Type"))
	a.Equal("internal", props.Get("ComplianceType"))
	a.Equal("custom-one", r.String())
}
