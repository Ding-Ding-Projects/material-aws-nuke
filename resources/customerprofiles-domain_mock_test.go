package resources

import (
	"context"
	"testing"
	"time"

	"github.com/gotidy/ptr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/customerprofiles"
	customerprofilestypes "github.com/aws/aws-sdk-go-v2/service/customerprofiles/types"
)

type mockCustomerProfilesDomainClient struct {
	mock.Mock
}

func (m *mockCustomerProfilesDomainClient) ListDomains(ctx context.Context,
	params *customerprofiles.ListDomainsInput, _ ...func(*customerprofiles.Options),
) (*customerprofiles.ListDomainsOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*customerprofiles.ListDomainsOutput), args.Error(1)
}

func (m *mockCustomerProfilesDomainClient) DeleteDomain(ctx context.Context,
	params *customerprofiles.DeleteDomainInput, _ ...func(*customerprofiles.Options),
) (*customerprofiles.DeleteDomainOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*customerprofiles.DeleteDomainOutput), args.Error(1)
}

func Test_CustomerProfilesDomain_Properties(t *testing.T) {
	a := assert.New(t)
	now := time.Now().UTC().Truncate(time.Second)

	r := &CustomerProfilesDomain{
		Name:          ptr.String("cpd-name"),
		CreatedAt:     &now,
		LastUpdatedAt: &now,
		Tags:          map[string]string{"cpd-tag": "cpd-tag-value"},
	}

	props := r.Properties()

	a.Equal("cpd-name", props.Get("Name"))
	a.Equal(now.Format(time.RFC3339), props.Get("CreatedAt"))
	a.Equal(now.Format(time.RFC3339), props.Get("LastUpdatedAt"))
	a.Equal("cpd-tag-value", props.Get("tag:cpd-tag"))
}

func Test_CustomerProfilesDomain_String(t *testing.T) {
	a := assert.New(t)

	r := &CustomerProfilesDomain{
		Name: ptr.String("cpd-name-string"),
	}

	a.Equal("cpd-name-string", r.String())
}

func Test_Mock_CustomerProfilesDomain_Remove(t *testing.T) {
	a := assert.New(t)

	mockSvc := new(mockCustomerProfilesDomainClient)

	r := &CustomerProfilesDomain{
		svc:  mockSvc,
		Name: ptr.String("cpd-name-remove"),
	}

	mockSvc.On("DeleteDomain", mock.Anything, &customerprofiles.DeleteDomainInput{
		DomainName: ptr.String("cpd-name-remove"),
	}).Return(&customerprofiles.DeleteDomainOutput{}, nil).Once()

	err := r.Remove(context.TODO())
	a.NoError(err)
	mockSvc.AssertExpectations(t)
}

func Test_Mock_CustomerProfilesDomain_List(t *testing.T) {
	a := assert.New(t)
	tagKey := "cpd-tag"
	tagValue := "cpd-tag-value"
	now := time.Now().UTC().Truncate(time.Second)

	mockSvc := new(mockCustomerProfilesDomainClient)

	firstPage := mock.MatchedBy(func(in *customerprofiles.ListDomainsInput) bool {
		return in.NextToken == nil
	})
	secondPage := mock.MatchedBy(func(in *customerprofiles.ListDomainsInput) bool {
		return aws.ToString(in.NextToken) == "cpd-page-2"
	})

	page1 := &customerprofiles.ListDomainsOutput{
		Items: []customerprofilestypes.ListDomainItem{
			{
				DomainName:    ptr.String("cpd-name-0"),
				CreatedAt:     &now,
				LastUpdatedAt: &now,
				Tags:          map[string]string{tagKey: tagValue},
			},
		},
		NextToken: ptr.String("cpd-page-2"),
	}
	mockSvc.On("ListDomains", mock.Anything, firstPage).Return(page1, nil).Once()

	page2 := &customerprofiles.ListDomainsOutput{
		Items: []customerprofilestypes.ListDomainItem{
			{
				DomainName:    ptr.String("cpd-name-1"),
				CreatedAt:     &now,
				LastUpdatedAt: &now,
				Tags:          map[string]string{tagKey: tagValue},
			},
		},
	}
	mockSvc.On("ListDomains", mock.Anything, secondPage).Return(page2, nil).Once()

	lister := CustomerProfilesDomainLister{mockSvc: mockSvc}

	resources, err := lister.List(context.TODO(), testListerOpts)
	a.NoError(err)
	a.Len(resources, 2)

	r := resources[0].(*CustomerProfilesDomain)
	a.Equal("cpd-name-0", aws.ToString(r.Name))
	a.Equal(now, *r.CreatedAt)
	a.Equal(now, *r.LastUpdatedAt)
	a.Equal(tagValue, r.Tags[tagKey])

	r = resources[1].(*CustomerProfilesDomain)
	a.Equal("cpd-name-1", aws.ToString(r.Name))
	a.Equal(now, *r.CreatedAt)
	a.Equal(now, *r.LastUpdatedAt)
	a.Equal(tagValue, r.Tags[tagKey])

	mockSvc.AssertExpectations(t)
}
