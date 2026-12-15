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

type mockB2BiCapabilityClient struct {
	mock.Mock
}

func (m *mockB2BiCapabilityClient) ListCapabilities(ctx context.Context, params *b2bi.ListCapabilitiesInput,
	_ ...func(*b2bi.Options)) (*b2bi.ListCapabilitiesOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*b2bi.ListCapabilitiesOutput), args.Error(1)
}

func (m *mockB2BiCapabilityClient) DeleteCapability(ctx context.Context, params *b2bi.DeleteCapabilityInput,
	_ ...func(*b2bi.Options)) (*b2bi.DeleteCapabilityOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*b2bi.DeleteCapabilityOutput), args.Error(1)
}

func Test_Mock_B2BiCapability_List(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockB2BiCapabilityClient)

	mockSvc.On("ListCapabilities", mock.Anything, mock.MatchedBy(func(in *b2bi.ListCapabilitiesInput) bool {
		return in.NextToken == nil
	})).Return(&b2bi.ListCapabilitiesOutput{
		Capabilities: []b2bitypes.CapabilitySummary{
			{CapabilityId: ptr.String("ca-1"), Name: ptr.String("first"), Type: b2bitypes.CapabilityTypeEdi},
		},
		NextToken: ptr.String(mockNextPageToken),
	}, nil).Once()

	mockSvc.On("ListCapabilities", mock.Anything, mock.MatchedBy(func(in *b2bi.ListCapabilitiesInput) bool {
		return in.NextToken != nil && *in.NextToken == mockNextPageToken
	})).Return(&b2bi.ListCapabilitiesOutput{
		Capabilities: []b2bitypes.CapabilitySummary{
			{CapabilityId: ptr.String("ca-2")},
		},
	}, nil).Once()

	lister := B2BiCapabilityLister{mockSvc: mockSvc}
	resources, err := lister.List(context.TODO(), testListerOpts)
	a.Nil(err)
	a.Len(resources, 2)

	first := resources[0].(*B2BiCapability)
	a.Equal("ca-1", *first.ID)
	a.Equal("edi", first.Type)
	a.Equal("first", first.String())
	// The second item has no name, so its identifier is used.
	a.Equal("ca-2", resources[1].(*B2BiCapability).String())
	mockSvc.AssertExpectations(t)
}

func Test_Mock_B2BiCapability_Remove(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockB2BiCapabilityClient)

	mockSvc.On("DeleteCapability", mock.Anything, &b2bi.DeleteCapabilityInput{
		CapabilityId: ptr.String("ca-1"),
	}).Return(&b2bi.DeleteCapabilityOutput{}, nil)

	r := B2BiCapability{svc: mockSvc, ID: ptr.String("ca-1"), Name: ptr.String("first")}
	a.Nil(r.Remove(context.TODO()))
	mockSvc.AssertExpectations(t)
}

func Test_B2BiCapability_Properties(t *testing.T) {
	a := assert.New(t)
	now := time.Now().UTC()

	r := B2BiCapability{
		ID:        ptr.String("ca-1"),
		Name:      ptr.String("first"),
		Type:      "edi",
		CreatedAt: &now,
	}

	props := r.Properties()
	a.Equal("ca-1", props.Get("ID"))
	a.Equal("first", props.Get("Name"))
	a.Equal("edi", props.Get("Type"))
	a.Equal(now.Format(time.RFC3339), props.Get("CreatedAt"))
	a.Equal("first", r.String())
}
