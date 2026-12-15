package resources

import (
	"context"
	"testing"
	"time"

	"github.com/gotidy/ptr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/datazone"
	datazonetypes "github.com/aws/aws-sdk-go-v2/service/datazone/types"
)

type mockDataZoneDomainClient struct {
	mock.Mock
}

func (m *mockDataZoneDomainClient) ListDomains(ctx context.Context,
	params *datazone.ListDomainsInput, _ ...func(*datazone.Options),
) (*datazone.ListDomainsOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*datazone.ListDomainsOutput), args.Error(1)
}

func (m *mockDataZoneDomainClient) ListTagsForResource(ctx context.Context,
	params *datazone.ListTagsForResourceInput, _ ...func(*datazone.Options),
) (*datazone.ListTagsForResourceOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*datazone.ListTagsForResourceOutput), args.Error(1)
}

func (m *mockDataZoneDomainClient) DeleteDomain(ctx context.Context,
	params *datazone.DeleteDomainInput, _ ...func(*datazone.Options),
) (*datazone.DeleteDomainOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*datazone.DeleteDomainOutput), args.Error(1)
}

func Test_DataZoneDomain_Properties(t *testing.T) {
	a := assert.New(t)
	now := time.Now().UTC().Truncate(time.Second)

	r := &DataZoneDomain{
		ID:            ptr.String("dzd-id"),
		ARN:           ptr.String("dzd-arn"),
		Name:          ptr.String("dzd-name"),
		Status:        "dzd-status",
		DomainVersion: "dzd-domain-version",
		CreatedAt:     &now,
		Tags:          map[string]string{"dzd-tag": "dzd-tag-value"},
	}

	props := r.Properties()

	a.Equal("dzd-id", props.Get("ID"))
	a.Equal("dzd-arn", props.Get("ARN"))
	a.Equal("dzd-name", props.Get("Name"))
	a.Equal("dzd-status", props.Get("Status"))
	a.Equal("dzd-domain-version", props.Get("DomainVersion"))
	a.Equal(now.Format(time.RFC3339), props.Get("CreatedAt"))
	a.Equal("dzd-tag-value", props.Get("tag:dzd-tag"))
}

func Test_DataZoneDomain_String(t *testing.T) {
	a := assert.New(t)

	r := &DataZoneDomain{
		Name: ptr.String("dzd-name-string"),
	}

	a.Equal("dzd-name-string", r.String())
}

func Test_DataZoneDomain_Filter_NotFiltered(t *testing.T) {
	a := assert.New(t)

	r := &DataZoneDomain{
		Status: string(datazonetypes.DomainStatusAvailable),
	}

	err := r.Filter()
	a.NoError(err)
}

func Test_DataZoneDomain_Filter_Filtered1(t *testing.T) {
	a := assert.New(t)

	r := &DataZoneDomain{
		Status: string(datazonetypes.DomainStatusDeleted),
	}

	err := r.Filter()
	a.Error(err)
	a.Contains(err.Error(), "already deleted")
}

func Test_Mock_DataZoneDomain_Remove(t *testing.T) {
	a := assert.New(t)

	mockSvc := new(mockDataZoneDomainClient)

	r := &DataZoneDomain{
		svc: mockSvc,
		ID:  ptr.String("dzd-id-remove"),
	}

	mockSvc.On("DeleteDomain", mock.Anything, &datazone.DeleteDomainInput{
		Identifier:    ptr.String("dzd-id-remove"),
		CascadeDelete: aws.Bool(true),
	}).Return(&datazone.DeleteDomainOutput{}, nil).Once()

	err := r.Remove(context.TODO())
	a.NoError(err)
	mockSvc.AssertExpectations(t)
}

func Test_Mock_DataZoneDomain_List(t *testing.T) {
	a := assert.New(t)
	tagKey := "dzd-tag"
	tagValue := "dzd-tag-value"
	now := time.Now().UTC().Truncate(time.Second)

	mockSvc := new(mockDataZoneDomainClient)

	firstPage := mock.MatchedBy(func(in *datazone.ListDomainsInput) bool {
		return in.NextToken == nil
	})
	secondPage := mock.MatchedBy(func(in *datazone.ListDomainsInput) bool {
		return aws.ToString(in.NextToken) == "dzd-page-2"
	})

	page1 := &datazone.ListDomainsOutput{
		Items: []datazonetypes.DomainSummary{
			{
				Id:            ptr.String("dzd-id-0"),
				Arn:           ptr.String("dzd-arn-0"),
				Name:          ptr.String("dzd-name-0"),
				Status:        "dzd-status-0",
				DomainVersion: "dzd-domain-version-0",
				CreatedAt:     &now,
			},
		},
		NextToken: ptr.String("dzd-page-2"),
	}
	mockSvc.On("ListDomains", mock.Anything, firstPage).Return(page1, nil).Once()

	page2 := &datazone.ListDomainsOutput{
		Items: []datazonetypes.DomainSummary{
			{
				Id:            ptr.String("dzd-id-1"),
				Arn:           ptr.String("dzd-arn-1"),
				Name:          ptr.String("dzd-name-1"),
				Status:        "dzd-status-1",
				DomainVersion: "dzd-domain-version-1",
				CreatedAt:     &now,
			},
		},
	}
	mockSvc.On("ListDomains", mock.Anything, secondPage).Return(page2, nil).Once()

	mockSvc.On("ListTagsForResource", mock.Anything, mock.Anything).Return(&datazone.ListTagsForResourceOutput{
		Tags: map[string]string{tagKey: tagValue},
	}, nil)

	lister := DataZoneDomainLister{mockSvc: mockSvc}

	resources, err := lister.List(context.TODO(), testListerOpts)
	a.NoError(err)
	a.Len(resources, 2)

	r := resources[0].(*DataZoneDomain)
	a.Equal("dzd-id-0", aws.ToString(r.ID))
	a.Equal("dzd-arn-0", aws.ToString(r.ARN))
	a.Equal("dzd-name-0", aws.ToString(r.Name))
	a.Equal("dzd-status-0", r.Status)
	a.Equal("dzd-domain-version-0", r.DomainVersion)
	a.Equal(now, *r.CreatedAt)
	a.Equal(tagValue, r.Tags[tagKey])

	r = resources[1].(*DataZoneDomain)
	a.Equal("dzd-id-1", aws.ToString(r.ID))
	a.Equal("dzd-arn-1", aws.ToString(r.ARN))
	a.Equal("dzd-name-1", aws.ToString(r.Name))
	a.Equal("dzd-status-1", r.Status)
	a.Equal("dzd-domain-version-1", r.DomainVersion)
	a.Equal(now, *r.CreatedAt)
	a.Equal(tagValue, r.Tags[tagKey])

	mockSvc.AssertExpectations(t)
}
