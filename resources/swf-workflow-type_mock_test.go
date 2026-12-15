package resources

import (
	"context"
	"testing"
	"time"

	"github.com/gotidy/ptr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"github.com/aws/aws-sdk-go-v2/service/swf"
	swftypes "github.com/aws/aws-sdk-go-v2/service/swf/types"
)

func Test_Mock_SWFWorkflowType_List(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockSWFClient)

	mockSvc.On("ListDomains", mock.Anything, mock.MatchedBy(func(in *swf.ListDomainsInput) bool {
		return in.RegistrationStatus == swftypes.RegistrationStatusRegistered
	})).Return(&swf.ListDomainsOutput{
		DomainInfos: []swftypes.DomainInfo{{Name: ptr.String(testLiveDomain)}},
	}, nil).Once()
	mockSvc.On("ListDomains", mock.Anything, mock.MatchedBy(func(in *swf.ListDomainsInput) bool {
		return in.RegistrationStatus == swftypes.RegistrationStatusDeprecated
	})).Return(&swf.ListDomainsOutput{
		DomainInfos: []swftypes.DomainInfo{{Name: ptr.String("old")}},
	}, nil).Once()

	mockSvc.On("ListWorkflowTypes", mock.Anything, mock.MatchedBy(func(in *swf.ListWorkflowTypesInput) bool {
		return *in.Domain == testLiveDomain && in.RegistrationStatus == swftypes.RegistrationStatusRegistered &&
			in.NextPageToken == nil
	})).Return(&swf.ListWorkflowTypesOutput{
		TypeInfos: []swftypes.WorkflowTypeInfo{
			{WorkflowType: &swftypes.WorkflowType{Name: ptr.String("a"), Version: ptr.String("1")},
				Status: swftypes.RegistrationStatusRegistered},
		},
		NextPageToken: ptr.String(mockNextPageToken),
	}, nil).Once()
	mockSvc.On("ListWorkflowTypes", mock.Anything, mock.MatchedBy(func(in *swf.ListWorkflowTypesInput) bool {
		return *in.Domain == testLiveDomain && in.RegistrationStatus == swftypes.RegistrationStatusRegistered &&
			in.NextPageToken != nil && *in.NextPageToken == mockNextPageToken
	})).Return(&swf.ListWorkflowTypesOutput{
		TypeInfos: []swftypes.WorkflowTypeInfo{
			{WorkflowType: &swftypes.WorkflowType{Name: ptr.String("b"), Version: ptr.String("1")},
				Status: swftypes.RegistrationStatusRegistered},
		},
	}, nil).Once()
	mockSvc.On("ListWorkflowTypes", mock.Anything, mock.MatchedBy(func(in *swf.ListWorkflowTypesInput) bool {
		return *in.Domain == testLiveDomain && in.RegistrationStatus == swftypes.RegistrationStatusDeprecated
	})).Return(&swf.ListWorkflowTypesOutput{}, nil).Once()
	mockSvc.On("ListWorkflowTypes", mock.Anything, mock.MatchedBy(func(in *swf.ListWorkflowTypesInput) bool {
		return *in.Domain == "old" && in.RegistrationStatus == swftypes.RegistrationStatusRegistered
	})).Return(&swf.ListWorkflowTypesOutput{}, nil).Once()
	mockSvc.On("ListWorkflowTypes", mock.Anything, mock.MatchedBy(func(in *swf.ListWorkflowTypesInput) bool {
		return *in.Domain == "old" && in.RegistrationStatus == swftypes.RegistrationStatusDeprecated
	})).Return(&swf.ListWorkflowTypesOutput{
		TypeInfos: []swftypes.WorkflowTypeInfo{
			{WorkflowType: &swftypes.WorkflowType{Name: ptr.String("c"), Version: ptr.String("2")},
				Status: swftypes.RegistrationStatusDeprecated},
		},
	}, nil).Once()

	lister := SWFWorkflowTypeLister{mockSvc: mockSvc}
	resources, err := lister.List(context.TODO(), testListerOpts)
	a.Nil(err)
	a.Len(resources, 3)
	a.Equal("live/a:1", resources[0].(*SWFWorkflowType).String())
	a.Equal("live/b:1", resources[1].(*SWFWorkflowType).String())
	a.Equal("old/c:2", resources[2].(*SWFWorkflowType).String())
	a.Equal("DEPRECATED", resources[2].(*SWFWorkflowType).Status)
	mockSvc.AssertExpectations(t)
}

func Test_Mock_SWFWorkflowType_Remove_Registered(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockSWFClient)

	typ := &swftypes.WorkflowType{Name: ptr.String("a"), Version: ptr.String("1")}
	mockSvc.On("DeprecateWorkflowType", mock.Anything, &swf.DeprecateWorkflowTypeInput{
		Domain:       ptr.String(testLiveDomain),
		WorkflowType: typ,
	}).Return(&swf.DeprecateWorkflowTypeOutput{}, nil).Once()
	mockSvc.On("DeleteWorkflowType", mock.Anything, &swf.DeleteWorkflowTypeInput{
		Domain:       ptr.String(testLiveDomain),
		WorkflowType: typ,
	}).Return(&swf.DeleteWorkflowTypeOutput{}, nil).Once()

	r := SWFWorkflowType{svc: mockSvc, Domain: ptr.String(testLiveDomain), Name: ptr.String("a"), Version: ptr.String("1"),
		Status: "REGISTERED"}
	a.Nil(r.Remove(context.TODO()))
	mockSvc.AssertExpectations(t)
}

func Test_Mock_SWFWorkflowType_Remove_Deprecated(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockSWFClient)

	mockSvc.On("DeleteWorkflowType", mock.Anything, &swf.DeleteWorkflowTypeInput{
		Domain:       ptr.String("old"),
		WorkflowType: &swftypes.WorkflowType{Name: ptr.String("c"), Version: ptr.String("2")},
	}).Return(&swf.DeleteWorkflowTypeOutput{}, nil).Once()

	r := SWFWorkflowType{svc: mockSvc, Domain: ptr.String("old"), Name: ptr.String("c"), Version: ptr.String("2"),
		Status: "DEPRECATED"}
	a.Nil(r.Remove(context.TODO()))
	mockSvc.AssertNotCalled(t, "DeprecateWorkflowType", mock.Anything, mock.Anything)
	mockSvc.AssertExpectations(t)
}

func Test_Mock_SWFWorkflowType_Properties(t *testing.T) {
	a := assert.New(t)
	now := time.Now().UTC()

	r := SWFWorkflowType{
		Domain:       ptr.String(testLiveDomain),
		Name:         ptr.String("a"),
		Version:      ptr.String("1"),
		Status:       "REGISTERED",
		CreationDate: &now,
	}

	props := r.Properties()
	a.Equal(testLiveDomain, props.Get("Domain"))
	a.Equal("a", props.Get("Name"))
	a.Equal("1", props.Get("Version"))
	a.Equal("REGISTERED", props.Get("Status"))
	a.Equal(now.Format(time.RFC3339), props.Get("CreationDate"))
	a.Equal("live/a:1", r.String())
}
