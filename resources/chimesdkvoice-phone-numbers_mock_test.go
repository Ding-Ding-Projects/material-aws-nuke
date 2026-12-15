package resources

import (
	"context"
	"testing"

	"github.com/gotidy/ptr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"github.com/aws/aws-sdk-go-v2/service/chimesdkvoice"
	chimesdkvoicetypes "github.com/aws/aws-sdk-go-v2/service/chimesdkvoice/types"
)

type mockChimeSDKVoicePhoneNumberClient struct {
	mock.Mock
}

func (m *mockChimeSDKVoicePhoneNumberClient) ListPhoneNumbers(ctx context.Context, params *chimesdkvoice.ListPhoneNumbersInput,
	_ ...func(*chimesdkvoice.Options)) (*chimesdkvoice.ListPhoneNumbersOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*chimesdkvoice.ListPhoneNumbersOutput), args.Error(1)
}

func (m *mockChimeSDKVoicePhoneNumberClient) DisassociatePhoneNumbersFromVoiceConnector(ctx context.Context,
	params *chimesdkvoice.DisassociatePhoneNumbersFromVoiceConnectorInput,
	_ ...func(*chimesdkvoice.Options)) (*chimesdkvoice.DisassociatePhoneNumbersFromVoiceConnectorOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*chimesdkvoice.DisassociatePhoneNumbersFromVoiceConnectorOutput), args.Error(1)
}

func (m *mockChimeSDKVoicePhoneNumberClient) DisassociatePhoneNumbersFromVoiceConnectorGroup(ctx context.Context,
	params *chimesdkvoice.DisassociatePhoneNumbersFromVoiceConnectorGroupInput,
	_ ...func(*chimesdkvoice.Options)) (*chimesdkvoice.DisassociatePhoneNumbersFromVoiceConnectorGroupOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*chimesdkvoice.DisassociatePhoneNumbersFromVoiceConnectorGroupOutput), args.Error(1)
}

func (m *mockChimeSDKVoicePhoneNumberClient) DeletePhoneNumber(ctx context.Context, params *chimesdkvoice.DeletePhoneNumberInput,
	_ ...func(*chimesdkvoice.Options)) (*chimesdkvoice.DeletePhoneNumberOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*chimesdkvoice.DeletePhoneNumberOutput), args.Error(1)
}

func Test_Mock_ChimeSDKVoicePhoneNumber_List(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockChimeSDKVoicePhoneNumberClient)

	mockSvc.On("ListPhoneNumbers", mock.Anything, mock.MatchedBy(func(in *chimesdkvoice.ListPhoneNumbersInput) bool {
		return in.NextToken == nil
	})).Return(&chimesdkvoice.ListPhoneNumbersOutput{
		PhoneNumbers: []chimesdkvoicetypes.PhoneNumber{
			{PhoneNumberId: ptr.String("+15555550100"), E164PhoneNumber: ptr.String("+15555550100"), Country: ptr.String("US"),
				Status: chimesdkvoicetypes.PhoneNumberStatusAssigned, Type: chimesdkvoicetypes.PhoneNumberTypeLocal,
				ProductType: chimesdkvoicetypes.PhoneNumberProductTypeVoiceConnector,
				Associations: []chimesdkvoicetypes.PhoneNumberAssociation{
					{Name: chimesdkvoicetypes.PhoneNumberAssociationNameVoiceConnectorId, Value: ptr.String("vc-1")},
				}},
		},
		NextToken: ptr.String(mockNextPageToken),
	}, nil).Once()

	mockSvc.On("ListPhoneNumbers", mock.Anything, mock.MatchedBy(func(in *chimesdkvoice.ListPhoneNumbersInput) bool {
		return in.NextToken != nil && *in.NextToken == mockNextPageToken
	})).Return(&chimesdkvoice.ListPhoneNumbersOutput{
		PhoneNumbers: []chimesdkvoicetypes.PhoneNumber{
			{PhoneNumberId: ptr.String("+15555550101"), E164PhoneNumber: ptr.String("+15555550101"),
				Status: chimesdkvoicetypes.PhoneNumberStatusDeleteInProgress},
		},
	}, nil).Once()

	lister := ChimeSDKVoicePhoneNumberLister{mockSvc: mockSvc}
	resources, err := lister.List(context.TODO(), testListerOpts)
	a.Nil(err)
	a.Len(resources, 2)

	first := resources[0].(*ChimeSDKVoicePhoneNumber)
	a.Equal("+15555550100", first.String())
	a.Equal("Assigned", first.Status)
	a.Len(first.associations, 1)
	a.Nil(first.Filter())
	a.NotNil(resources[1].(*ChimeSDKVoicePhoneNumber).Filter())
	mockSvc.AssertExpectations(t)
}

func Test_Mock_ChimeSDKVoicePhoneNumber_Remove_Associated(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockChimeSDKVoicePhoneNumberClient)

	mockSvc.On("DisassociatePhoneNumbersFromVoiceConnector", mock.Anything,
		&chimesdkvoice.DisassociatePhoneNumbersFromVoiceConnectorInput{
			VoiceConnectorId: ptr.String("vc-1"),
			E164PhoneNumbers: []string{"+15555550100"},
		}).Return(&chimesdkvoice.DisassociatePhoneNumbersFromVoiceConnectorOutput{}, nil).Once()

	mockSvc.On("DisassociatePhoneNumbersFromVoiceConnectorGroup", mock.Anything,
		&chimesdkvoice.DisassociatePhoneNumbersFromVoiceConnectorGroupInput{
			VoiceConnectorGroupId: ptr.String("vcg-1"),
			E164PhoneNumbers:      []string{"+15555550100"},
		}).Return(&chimesdkvoice.DisassociatePhoneNumbersFromVoiceConnectorGroupOutput{}, nil).Once()

	mockSvc.On("DeletePhoneNumber", mock.Anything, &chimesdkvoice.DeletePhoneNumberInput{
		PhoneNumberId: ptr.String("+15555550100"),
	}).Return(&chimesdkvoice.DeletePhoneNumberOutput{}, nil).Once()

	r := ChimeSDKVoicePhoneNumber{
		svc:        mockSvc,
		ID:         ptr.String("+15555550100"),
		E164Number: ptr.String("+15555550100"),
		associations: []chimesdkvoicetypes.PhoneNumberAssociation{
			{Name: chimesdkvoicetypes.PhoneNumberAssociationNameVoiceConnectorId, Value: ptr.String("vc-1")},
			{Name: chimesdkvoicetypes.PhoneNumberAssociationNameVoiceConnectorGroupId, Value: ptr.String("vcg-1")},
			// SIP rule associations are cleared by deleting the SIP rule, which runs first.
			{Name: chimesdkvoicetypes.PhoneNumberAssociationNameSipRuleId, Value: ptr.String("rule-1")},
		},
	}
	a.Nil(r.Remove(context.TODO()))
	mockSvc.AssertExpectations(t)
}

func Test_Mock_ChimeSDKVoicePhoneNumber_Remove_DisassociateError(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockChimeSDKVoicePhoneNumberClient)

	mockSvc.On("DisassociatePhoneNumbersFromVoiceConnector", mock.Anything, mock.Anything).Return(
		&chimesdkvoice.DisassociatePhoneNumbersFromVoiceConnectorOutput{
			PhoneNumberErrors: []chimesdkvoicetypes.PhoneNumberError{
				{PhoneNumberId: ptr.String("+15555550100"), ErrorCode: chimesdkvoicetypes.ErrorCodeConflict,
					ErrorMessage: ptr.String("in use")},
			},
		}, nil).Once()

	r := ChimeSDKVoicePhoneNumber{
		svc:        mockSvc,
		ID:         ptr.String("+15555550100"),
		E164Number: ptr.String("+15555550100"),
		associations: []chimesdkvoicetypes.PhoneNumberAssociation{
			{Name: chimesdkvoicetypes.PhoneNumberAssociationNameVoiceConnectorId, Value: ptr.String("vc-1")},
		},
	}
	err := r.Remove(context.TODO())
	a.NotNil(err)
	a.Contains(err.Error(), "in use")
	mockSvc.AssertNotCalled(t, "DeletePhoneNumber", mock.Anything, mock.Anything)
}

func Test_ChimeSDKVoicePhoneNumber_Filter(t *testing.T) {
	a := assert.New(t)

	for _, status := range []chimesdkvoicetypes.PhoneNumberStatus{
		chimesdkvoicetypes.PhoneNumberStatusAssigned, chimesdkvoicetypes.PhoneNumberStatusUnassigned,
		chimesdkvoicetypes.PhoneNumberStatusAcquireFailed, chimesdkvoicetypes.PhoneNumberStatusReleaseFailed,
		chimesdkvoicetypes.PhoneNumberStatusDeleteFailed,
	} {
		r := ChimeSDKVoicePhoneNumber{E164Number: ptr.String("+15555550100"), Status: string(status)}
		a.Nil(r.Filter(), string(status))
	}

	for _, status := range []chimesdkvoicetypes.PhoneNumberStatus{
		chimesdkvoicetypes.PhoneNumberStatusDeleteInProgress, chimesdkvoicetypes.PhoneNumberStatusReleaseInProgress,
		chimesdkvoicetypes.PhoneNumberStatusAcquireInProgress, chimesdkvoicetypes.PhoneNumberStatusPortinInProgress,
		chimesdkvoicetypes.PhoneNumberStatusPortinCancelRequested, chimesdkvoicetypes.PhoneNumberStatusCancelled,
	} {
		r := ChimeSDKVoicePhoneNumber{E164Number: ptr.String("+15555550100"), Status: string(status)}
		a.NotNil(r.Filter(), string(status))
	}
}

func Test_ChimeSDKVoicePhoneNumber_Properties(t *testing.T) {
	a := assert.New(t)

	r := ChimeSDKVoicePhoneNumber{
		ID:          ptr.String("+15555550100"),
		E164Number:  ptr.String("+15555550100"),
		Country:     ptr.String("US"),
		Type:        "Local",
		ProductType: "VoiceConnector",
		Status:      "Assigned",
	}

	props := r.Properties()
	a.Equal("+15555550100", props.Get("E164Number"))
	a.Equal("US", props.Get("Country"))
	a.Equal("Local", props.Get("Type"))
	a.Equal("VoiceConnector", props.Get("ProductType"))
	a.Equal("Assigned", props.Get("Status"))
	a.Equal("+15555550100", r.String())
}
