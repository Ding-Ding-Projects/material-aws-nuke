package resources

import (
	"context"
	"testing"
	"time"

	"github.com/gotidy/ptr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"github.com/aws/aws-sdk-go-v2/service/b2bi"
	b2bitypes "github.com/aws/aws-sdk-go-v2/service/b2bi/types"
)

type mockB2BiPartnershipClient struct {
	mock.Mock
}

func (m *mockB2BiPartnershipClient) ListPartnerships(ctx context.Context, params *b2bi.ListPartnershipsInput,
	_ ...func(*b2bi.Options)) (*b2bi.ListPartnershipsOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*b2bi.ListPartnershipsOutput), args.Error(1)
}

func (m *mockB2BiPartnershipClient) DeletePartnership(ctx context.Context, params *b2bi.DeletePartnershipInput,
	_ ...func(*b2bi.Options)) (*b2bi.DeletePartnershipOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*b2bi.DeletePartnershipOutput), args.Error(1)
}

func Test_Mock_B2BiPartnership_List(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockB2BiPartnershipClient)

	mockSvc.On("ListPartnerships", mock.Anything, mock.MatchedBy(func(in *b2bi.ListPartnershipsInput) bool {
		return in.NextToken == nil
	})).Return(&b2bi.ListPartnershipsOutput{
		Partnerships: []b2bitypes.PartnershipSummary{
			{PartnershipId: ptr.String("ps-1"), Name: ptr.String("first"), ProfileId: ptr.String("p-1"), TradingPartnerId: ptr.String("tp-1")},
		},
		NextToken: ptr.String(mockNextPageToken),
	}, nil).Once()

	mockSvc.On("ListPartnerships", mock.Anything, mock.MatchedBy(func(in *b2bi.ListPartnershipsInput) bool {
		return in.NextToken != nil && *in.NextToken == mockNextPageToken
	})).Return(&b2bi.ListPartnershipsOutput{
		Partnerships: []b2bitypes.PartnershipSummary{
			{PartnershipId: ptr.String("ps-2")},
		},
	}, nil).Once()

	lister := B2BiPartnershipLister{mockSvc: mockSvc}
	resources, err := lister.List(context.TODO(), testListerOpts)
	a.Nil(err)
	a.Len(resources, 2)

	first := resources[0].(*B2BiPartnership)
	a.Equal("ps-1", *first.ID)
	a.Equal("p-1", *first.ProfileID)
	a.Equal("tp-1", *first.TradingPartnerID)
	a.Equal("first", first.String())
	// The second item has no name, so its identifier is used.
	a.Equal("ps-2", resources[1].(*B2BiPartnership).String())
	mockSvc.AssertExpectations(t)
}

func Test_Mock_B2BiPartnership_Remove(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockB2BiPartnershipClient)

	mockSvc.On("DeletePartnership", mock.Anything, &b2bi.DeletePartnershipInput{
		PartnershipId: ptr.String("ps-1"),
	}).Return(&b2bi.DeletePartnershipOutput{}, nil)

	r := B2BiPartnership{svc: mockSvc, ID: ptr.String("ps-1"), Name: ptr.String("first")}
	a.Nil(r.Remove(context.TODO()))
	mockSvc.AssertExpectations(t)
}

func Test_B2BiPartnership_Properties(t *testing.T) {
	a := assert.New(t)
	now := time.Now().UTC()

	r := B2BiPartnership{
		ID:               ptr.String("ps-1"),
		Name:             ptr.String("first"),
		ProfileID:        ptr.String("p-1"),
		TradingPartnerID: ptr.String("tp-1"),
		CreatedAt:        &now,
	}

	props := r.Properties()
	a.Equal("ps-1", props.Get("ID"))
	a.Equal("first", props.Get("Name"))
	a.Equal("p-1", props.Get("ProfileID"))
	a.Equal("tp-1", props.Get("TradingPartnerID"))
	a.Equal(now.Format(time.RFC3339), props.Get("CreatedAt"))
	a.Equal("first", r.String())
}
