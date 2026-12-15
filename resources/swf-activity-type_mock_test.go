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

const (
	testLiveDomain = "live"
	testOldDomain  = "old"
)

func Test_Mock_SWFActivityType_List(t *testing.T) {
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
		DomainInfos: []swftypes.DomainInfo{{Name: ptr.String(testOldDomain)}},
	}, nil).Once()

	mockSvc.On("ListActivityTypes", mock.Anything, mock.MatchedBy(func(in *swf.ListActivityTypesInput) bool {
		return *in.Domain == testLiveDomain && in.RegistrationStatus == swftypes.RegistrationStatusRegistered &&
			in.NextPageToken == nil
	})).Return(&swf.ListActivityTypesOutput{
		TypeInfos: []swftypes.ActivityTypeInfo{
			{ActivityType: &swftypes.ActivityType{Name: ptr.String("a"), Version: ptr.String("1")},
				Status: swftypes.RegistrationStatusRegistered},
		},
		NextPageToken: ptr.String(mockNextPageToken),
	}, nil).Once()
	mockSvc.On("ListActivityTypes", mock.Anything, mock.MatchedBy(func(in *swf.ListActivityTypesInput) bool {
		return *in.Domain == testLiveDomain && in.RegistrationStatus == swftypes.RegistrationStatusRegistered &&
			in.NextPageToken != nil && *in.NextPageToken == mockNextPageToken
	})).Return(&swf.ListActivityTypesOutput{
		TypeInfos: []swftypes.ActivityTypeInfo{
			{ActivityType: &swftypes.ActivityType{Name: ptr.String("b"), Version: ptr.String("1")},
				Status: swftypes.RegistrationStatusRegistered},
		},
	}, nil).Once()
	mockSvc.On("ListActivityTypes", mock.Anything, mock.MatchedBy(func(in *swf.ListActivityTypesInput) bool {
		return *in.Domain == testLiveDomain && in.RegistrationStatus == swftypes.RegistrationStatusDeprecated
	})).Return(&swf.ListActivityTypesOutput{}, nil).Once()
	mockSvc.On("ListActivityTypes", mock.Anything, mock.MatchedBy(func(in *swf.ListActivityTypesInput) bool {
		return *in.Domain == testOldDomain && in.RegistrationStatus == swftypes.RegistrationStatusRegistered
	})).Return(&swf.ListActivityTypesOutput{}, nil).Once()
	mockSvc.On("ListActivityTypes", mock.Anything, mock.MatchedBy(func(in *swf.ListActivityTypesInput) bool {
		return *in.Domain == testOldDomain && in.RegistrationStatus == swftypes.RegistrationStatusDeprecated
	})).Return(&swf.ListActivityTypesOutput{
		TypeInfos: []swftypes.ActivityTypeInfo{
			{ActivityType: &swftypes.ActivityType{Name: ptr.String("c"), Version: ptr.String("2")},
				Status: swftypes.RegistrationStatusDeprecated},
		},
	}, nil).Once()

	lister := SWFActivityTypeLister{mockSvc: mockSvc}
	resources, err := lister.List(context.TODO(), testListerOpts)
	a.Nil(err)
	a.Len(resources, 3)
	a.Equal("live/a:1", resources[0].(*SWFActivityType).String())
	a.Equal("live/b:1", resources[1].(*SWFActivityType).String())
	a.Equal("old/c:2", resources[2].(*SWFActivityType).String())
	a.Equal("DEPRECATED", resources[2].(*SWFActivityType).Status)
	mockSvc.AssertExpectations(t)
}

func Test_Mock_SWFActivityType_Remove_Registered(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockSWFClient)

	typ := &swftypes.ActivityType{Name: ptr.String("a"), Version: ptr.String("1")}
	mockSvc.On("DeprecateActivityType", mock.Anything, &swf.DeprecateActivityTypeInput{
		Domain:       ptr.String(testLiveDomain),
		ActivityType: typ,
	}).Return(&swf.DeprecateActivityTypeOutput{}, nil).Once()
	mockSvc.On("DeleteActivityType", mock.Anything, &swf.DeleteActivityTypeInput{
		Domain:       ptr.String(testLiveDomain),
		ActivityType: typ,
	}).Return(&swf.DeleteActivityTypeOutput{}, nil).Once()

	r := SWFActivityType{svc: mockSvc, Domain: ptr.String(testLiveDomain), Name: ptr.String("a"), Version: ptr.String("1"),
		Status: "REGISTERED"}
	a.Nil(r.Remove(context.TODO()))
	mockSvc.AssertExpectations(t)
}

func Test_Mock_SWFActivityType_Remove_Deprecated(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockSWFClient)

	mockSvc.On("DeleteActivityType", mock.Anything, &swf.DeleteActivityTypeInput{
		Domain:       ptr.String(testOldDomain),
		ActivityType: &swftypes.ActivityType{Name: ptr.String("c"), Version: ptr.String("2")},
	}).Return(&swf.DeleteActivityTypeOutput{}, nil).Once()

	r := SWFActivityType{svc: mockSvc, Domain: ptr.String(testOldDomain), Name: ptr.String("c"), Version: ptr.String("2"),
		Status: "DEPRECATED"}
	a.Nil(r.Remove(context.TODO()))
	mockSvc.AssertNotCalled(t, "DeprecateActivityType", mock.Anything, mock.Anything)
	mockSvc.AssertExpectations(t)
}

func Test_Mock_SWFActivityType_Properties(t *testing.T) {
	a := assert.New(t)
	now := time.Now().UTC()

	r := SWFActivityType{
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
