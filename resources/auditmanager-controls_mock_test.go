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

type mockAuditManagerControlClient struct {
	mock.Mock
}

func (m *mockAuditManagerControlClient) GetAccountStatus(ctx context.Context, params *auditmanager.GetAccountStatusInput,
	_ ...func(*auditmanager.Options)) (*auditmanager.GetAccountStatusOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*auditmanager.GetAccountStatusOutput), args.Error(1)
}

func (m *mockAuditManagerControlClient) ListControls(ctx context.Context, params *auditmanager.ListControlsInput,
	_ ...func(*auditmanager.Options)) (*auditmanager.ListControlsOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*auditmanager.ListControlsOutput), args.Error(1)
}

func (m *mockAuditManagerControlClient) DeleteControl(ctx context.Context, params *auditmanager.DeleteControlInput,
	_ ...func(*auditmanager.Options)) (*auditmanager.DeleteControlOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*auditmanager.DeleteControlOutput), args.Error(1)
}

func Test_Mock_AuditManagerControl_List(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockAuditManagerControlClient)

	mockSvc.On("GetAccountStatus", mock.Anything, mock.Anything).Return(&auditmanager.GetAccountStatusOutput{
		Status: auditmanagertypes.AccountStatusActive,
	}, nil)

	mockSvc.On("ListControls", mock.Anything, mock.MatchedBy(func(in *auditmanager.ListControlsInput) bool {
		return in.NextToken == nil && in.ControlType == auditmanagertypes.ControlTypeCustom
	})).Return(&auditmanager.ListControlsOutput{
		ControlMetadataList: []auditmanagertypes.ControlMetadata{
			{Id: ptr.String("ctl-1"), Name: ptr.String("encrypt-at-rest")},
		},
		NextToken: ptr.String(mockNextPageToken),
	}, nil).Once()

	mockSvc.On("ListControls", mock.Anything, mock.MatchedBy(func(in *auditmanager.ListControlsInput) bool {
		return in.NextToken != nil && *in.NextToken == mockNextPageToken && in.ControlType == auditmanagertypes.ControlTypeCustom
	})).Return(&auditmanager.ListControlsOutput{
		ControlMetadataList: []auditmanagertypes.ControlMetadata{
			{Id: ptr.String("ctl-2"), Name: ptr.String("mfa-required")},
		},
	}, nil).Once()

	lister := AuditManagerControlLister{mockSvc: mockSvc}
	resources, err := lister.List(context.TODO(), testListerOpts)
	a.Nil(err)
	a.Len(resources, 2)

	first := resources[0].(*AuditManagerControl)
	a.Equal("ctl-1", *first.ID)
	a.Equal(string(auditmanagertypes.ControlTypeCustom), first.Type)
	a.Nil(first.Filter())
	a.Equal("mfa-required", resources[1].(*AuditManagerControl).String())
	mockSvc.AssertExpectations(t)
}

func Test_Mock_AuditManagerControl_Remove(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockAuditManagerControlClient)

	mockSvc.On("DeleteControl", mock.Anything, &auditmanager.DeleteControlInput{
		ControlId: ptr.String("ctl-1"),
	}).Return(&auditmanager.DeleteControlOutput{}, nil)

	r := AuditManagerControl{svc: mockSvc, ID: ptr.String("ctl-1")}
	a.Nil(r.Remove(context.TODO()))
	mockSvc.AssertExpectations(t)
}

func Test_AuditManagerControl_Filter(t *testing.T) {
	a := assert.New(t)

	custom := AuditManagerControl{Name: ptr.String("custom"), Type: string(auditmanagertypes.ControlTypeCustom)}
	a.Nil(custom.Filter())

	standard := AuditManagerControl{Name: ptr.String("standard"), Type: "Standard"}
	a.NotNil(standard.Filter())

	core := AuditManagerControl{Name: ptr.String("core"), Type: "Core"}
	a.NotNil(core.Filter())
}

func Test_AuditManagerControl_Properties(t *testing.T) {
	a := assert.New(t)

	r := AuditManagerControl{
		ID:             ptr.String("ctl-1"),
		Name:           ptr.String("encrypt-at-rest"),
		Type:           string(auditmanagertypes.ControlTypeCustom),
		ControlSources: ptr.String("AWS Config"),
	}

	props := r.Properties()
	a.Equal("ctl-1", props.Get("ID"))
	a.Equal("encrypt-at-rest", props.Get("Name"))
	a.Equal(string(auditmanagertypes.ControlTypeCustom), props.Get("Type"))
	a.Equal("AWS Config", props.Get("ControlSources"))
	a.Equal("encrypt-at-rest", r.String())
}
