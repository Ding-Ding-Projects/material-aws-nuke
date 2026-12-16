package resources

import (
	"context"
	"testing"
	"time"

	"github.com/gotidy/ptr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"github.com/aws/aws-sdk-go-v2/service/outposts"
	outpoststypes "github.com/aws/aws-sdk-go-v2/service/outposts/types"
)

type mockOutpostsQuoteClient struct {
	mock.Mock
}

func (m *mockOutpostsQuoteClient) ListQuotes(ctx context.Context,
	params *outposts.ListQuotesInput, _ ...func(*outposts.Options),
) (*outposts.ListQuotesOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*outposts.ListQuotesOutput), args.Error(1)
}

func (m *mockOutpostsQuoteClient) DeleteQuote(ctx context.Context,
	params *outposts.DeleteQuoteInput, _ ...func(*outposts.Options),
) (*outposts.DeleteQuoteOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*outposts.DeleteQuoteOutput), args.Error(1)
}

func Test_Mock_OutpostsQuote_List(t *testing.T) {
	a := assert.New(t)
	testTime := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	mockSvc := new(mockOutpostsQuoteClient)

	mockSvc.On("ListQuotes", mock.Anything, mock.MatchedBy(func(in *outposts.ListQuotesInput) bool {
		return in.NextToken == nil
	})).Return(&outposts.ListQuotesOutput{
		Quotes: []outpoststypes.QuoteSummary{
			{
				QuoteId:        ptr.String("id-1"),
				OutpostArn:     ptr.String("outpostarn-1"),
				QuoteStatus:    outpoststypes.QuoteStatusCreated,
				CountryCode:    ptr.String("US"),
				Description:    ptr.String("description-1"),
				CreatedDate:    &testTime,
				ExpirationDate: &testTime,
			},
		},
		NextToken: ptr.String(mockNextPageToken),
	}, nil).Once()

	mockSvc.On("ListQuotes", mock.Anything, mock.MatchedBy(func(in *outposts.ListQuotesInput) bool {
		return ptr.ToString(in.NextToken) == mockNextPageToken
	})).Return(&outposts.ListQuotesOutput{
		Quotes: []outpoststypes.QuoteSummary{
			{
				QuoteId:        ptr.String("id-2"),
				OutpostArn:     ptr.String("outpostarn-2"),
				QuoteStatus:    outpoststypes.QuoteStatusCreated,
				CountryCode:    ptr.String("US"),
				Description:    ptr.String("description-2"),
				CreatedDate:    &testTime,
				ExpirationDate: &testTime,
			},
		},
	}, nil).Once()

	lister := OutpostsQuoteLister{mockSvc: mockSvc}

	resources, err := lister.List(context.TODO(), testListerOpts)
	a.Nil(err)
	a.Len(resources, 2)

	first := resources[0].(*OutpostsQuote)
	a.Equal("id-1", ptr.ToString(first.ID))
	a.Equal("outpostarn-1", ptr.ToString(first.OutpostARN))
	a.Equal(string(outpoststypes.QuoteStatusCreated), first.Status)
	a.Equal("US", ptr.ToString(first.CountryCode))
	a.Equal("description-1", ptr.ToString(first.Description))

	second := resources[1].(*OutpostsQuote)
	a.Equal("id-2", second.String())

	mockSvc.AssertExpectations(t)
}

func Test_Mock_OutpostsQuote_Remove(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockOutpostsQuoteClient)

	resource := OutpostsQuote{
		svc: mockSvc,
		ID:  ptr.String("id-1"),
	}

	mockSvc.On("DeleteQuote", mock.Anything, &outposts.DeleteQuoteInput{
		QuoteIdentifier: resource.ID,
	}).Return(&outposts.DeleteQuoteOutput{}, nil)

	err := resource.Remove(context.TODO())
	a.Nil(err)
	mockSvc.AssertExpectations(t)
}

func Test_OutpostsQuote_Properties(t *testing.T) {
	a := assert.New(t)
	testTime := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)

	resource := OutpostsQuote{
		ID:          ptr.String("id-1"),
		OutpostARN:  ptr.String("outpostarn-1"),
		Status:      string(outpoststypes.QuoteStatusCreated),
		CountryCode: ptr.String("US"),
		Description: ptr.String("description-1"),
		CreatedAt:   &testTime,
		ExpiresAt:   &testTime,
	}

	props := resource.Properties()
	a.Equal("id-1", props.Get("ID"))
	a.Equal("outpostarn-1", props.Get("OutpostARN"))
	a.Equal(string(outpoststypes.QuoteStatusCreated), props.Get("Status"))
	a.Equal("US", props.Get("CountryCode"))
	a.Equal("description-1", props.Get("Description"))
	a.Equal(testTime.Format(time.RFC3339), props.Get("CreatedAt"))
	a.Equal(testTime.Format(time.RFC3339), props.Get("ExpiresAt"))
}

func Test_OutpostsQuote_String(t *testing.T) {
	a := assert.New(t)

	resource := OutpostsQuote{
		ID: ptr.String("id-1"),
	}

	a.Equal("id-1", resource.String())
}

func Test_OutpostsQuote_Filter(t *testing.T) {
	cases := []struct {
		name      string
		resource  OutpostsQuote
		expectErr bool
	}{
		{
			name:      "OutpostsQuote created",
			resource:  OutpostsQuote{Status: string(outpoststypes.QuoteStatusCreated)},
			expectErr: false,
		},
		{
			name:      "OutpostsQuote expired",
			resource:  OutpostsQuote{Status: string(outpoststypes.QuoteStatusExpired)},
			expectErr: false,
		},
		{
			name:      "OutpostsQuote order submitted",
			resource:  OutpostsQuote{Status: string(outpoststypes.QuoteStatusOrderSubmitted)},
			expectErr: true,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.resource.Filter()
			if tc.expectErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}
