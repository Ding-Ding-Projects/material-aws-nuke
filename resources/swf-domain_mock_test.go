package resources

import (
	"context"
	"testing"

	"github.com/gotidy/ptr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"github.com/aws/aws-sdk-go-v2/service/swf"
	swftypes "github.com/aws/aws-sdk-go-v2/service/swf/types"
)

type mockSWFClient struct {
	mock.Mock
}

func (m *mockSWFClient) ListDomains(ctx context.Context, params *swf.ListDomainsInput,
	_ ...func(*swf.Options)) (*swf.ListDomainsOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*swf.ListDomainsOutput), args.Error(1)
}

func (m *mockSWFClient) DeprecateDomain(ctx context.Context, params *swf.DeprecateDomainInput,
	_ ...func(*swf.Options)) (*swf.DeprecateDomainOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*swf.DeprecateDomainOutput), args.Error(1)
}

func (m *mockSWFClient) ListWorkflowTypes(ctx context.Context, params *swf.ListWorkflowTypesInput,
	_ ...func(*swf.Options)) (*swf.ListWorkflowTypesOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*swf.ListWorkflowTypesOutput), args.Error(1)
}

func (m *mockSWFClient) DeprecateWorkflowType(ctx context.Context, params *swf.DeprecateWorkflowTypeInput,
	_ ...func(*swf.Options)) (*swf.DeprecateWorkflowTypeOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*swf.DeprecateWorkflowTypeOutput), args.Error(1)
}

func (m *mockSWFClient) DeleteWorkflowType(ctx context.Context, params *swf.DeleteWorkflowTypeInput,
	_ ...func(*swf.Options)) (*swf.DeleteWorkflowTypeOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*swf.DeleteWorkflowTypeOutput), args.Error(1)
}

func (m *mockSWFClient) ListActivityTypes(ctx context.Context, params *swf.ListActivityTypesInput,
	_ ...func(*swf.Options)) (*swf.ListActivityTypesOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*swf.ListActivityTypesOutput), args.Error(1)
}

func (m *mockSWFClient) DeprecateActivityType(ctx context.Context, params *swf.DeprecateActivityTypeInput,
	_ ...func(*swf.Options)) (*swf.DeprecateActivityTypeOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*swf.DeprecateActivityTypeOutput), args.Error(1)
}

func (m *mockSWFClient) DeleteActivityType(ctx context.Context, params *swf.DeleteActivityTypeInput,
	_ ...func(*swf.Options)) (*swf.DeleteActivityTypeOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*swf.DeleteActivityTypeOutput), args.Error(1)
}

func Test_Mock_SWFDomain_List(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockSWFClient)

	mockSvc.On("ListDomains", mock.Anything, mock.MatchedBy(func(in *swf.ListDomainsInput) bool {
		return in.RegistrationStatus == swftypes.RegistrationStatusRegistered && in.NextPageToken == nil
	})).Return(&swf.ListDomainsOutput{
		DomainInfos: []swftypes.DomainInfo{
			{Name: ptr.String("one"), Status: swftypes.RegistrationStatusRegistered},
		},
		NextPageToken: ptr.String(mockNextPageToken),
	}, nil).Once()
	mockSvc.On("ListDomains", mock.Anything, mock.MatchedBy(func(in *swf.ListDomainsInput) bool {
		return in.RegistrationStatus == swftypes.RegistrationStatusRegistered &&
			in.NextPageToken != nil && *in.NextPageToken == mockNextPageToken
	})).Return(&swf.ListDomainsOutput{
		DomainInfos: []swftypes.DomainInfo{
			{Name: ptr.String("two"), Status: swftypes.RegistrationStatusRegistered},
		},
	}, nil).Once()

	lister := SWFDomainLister{mockSvc: mockSvc}
	resources, err := lister.List(context.TODO(), testListerOpts)
	a.Nil(err)
	a.Len(resources, 2)
	a.Equal("one", resources[0].(*SWFDomain).String())
	a.Equal("two", resources[1].(*SWFDomain).String())

	// Deprecated domains are never requested: deprecation is as far as SWF goes.
	mockSvc.AssertNotCalled(t, "ListDomains", mock.Anything, mock.MatchedBy(func(in *swf.ListDomainsInput) bool {
		return in.RegistrationStatus == swftypes.RegistrationStatusDeprecated
	}))
	mockSvc.AssertExpectations(t)
}

func Test_Mock_SWFDomain_Remove(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockSWFClient)

	mockSvc.On("DeprecateDomain", mock.Anything, &swf.DeprecateDomainInput{
		Name: ptr.String("one"),
	}).Return(&swf.DeprecateDomainOutput{}, nil)

	r := SWFDomain{svc: mockSvc, Name: ptr.String("one")}
	a.Nil(r.Remove(context.TODO()))
	mockSvc.AssertExpectations(t)
}

func Test_Mock_SWFDomain_Properties(t *testing.T) {
	a := assert.New(t)

	r := SWFDomain{
		Name:        ptr.String("one"),
		ARN:         ptr.String("arn:aws:swf:us-east-2:012345678901:/domain/one"),
		Status:      "REGISTERED",
		Description: ptr.String("test domain"),
	}

	props := r.Properties()
	a.Equal("one", props.Get("Name"))
	a.Equal("arn:aws:swf:us-east-2:012345678901:/domain/one", props.Get("ARN"))
	a.Equal("REGISTERED", props.Get("Status"))
	a.Equal("test domain", props.Get("Description"))
	a.Equal("one", r.String())
}
