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

type mockB2BiProfileClient struct {
	mock.Mock
}

func (m *mockB2BiProfileClient) ListProfiles(ctx context.Context, params *b2bi.ListProfilesInput,
	_ ...func(*b2bi.Options)) (*b2bi.ListProfilesOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*b2bi.ListProfilesOutput), args.Error(1)
}

func (m *mockB2BiProfileClient) DeleteProfile(ctx context.Context, params *b2bi.DeleteProfileInput,
	_ ...func(*b2bi.Options)) (*b2bi.DeleteProfileOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*b2bi.DeleteProfileOutput), args.Error(1)
}

func Test_Mock_B2BiProfile_List(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockB2BiProfileClient)

	mockSvc.On("ListProfiles", mock.Anything, mock.MatchedBy(func(in *b2bi.ListProfilesInput) bool {
		return in.NextToken == nil
	})).Return(&b2bi.ListProfilesOutput{
		Profiles: []b2bitypes.ProfileSummary{
			{ProfileId: ptr.String("p-1"), Name: ptr.String("first"), BusinessName: ptr.String("Example Corp")},
		},
		NextToken: ptr.String(mockNextPageToken),
	}, nil).Once()

	mockSvc.On("ListProfiles", mock.Anything, mock.MatchedBy(func(in *b2bi.ListProfilesInput) bool {
		return in.NextToken != nil && *in.NextToken == mockNextPageToken
	})).Return(&b2bi.ListProfilesOutput{
		Profiles: []b2bitypes.ProfileSummary{
			{ProfileId: ptr.String("p-2")},
		},
	}, nil).Once()

	lister := B2BiProfileLister{mockSvc: mockSvc}
	resources, err := lister.List(context.TODO(), testListerOpts)
	a.Nil(err)
	a.Len(resources, 2)

	first := resources[0].(*B2BiProfile)
	a.Equal("p-1", *first.ID)
	a.Equal("Example Corp", *first.BusinessName)
	a.Equal("first", first.String())
	// The second item has no name, so its identifier is used.
	a.Equal("p-2", resources[1].(*B2BiProfile).String())
	mockSvc.AssertExpectations(t)
}

func Test_Mock_B2BiProfile_Remove(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockB2BiProfileClient)

	mockSvc.On("DeleteProfile", mock.Anything, &b2bi.DeleteProfileInput{
		ProfileId: ptr.String("p-1"),
	}).Return(&b2bi.DeleteProfileOutput{}, nil)

	r := B2BiProfile{svc: mockSvc, ID: ptr.String("p-1"), Name: ptr.String("first")}
	a.Nil(r.Remove(context.TODO()))
	mockSvc.AssertExpectations(t)
}

func Test_B2BiProfile_Properties(t *testing.T) {
	a := assert.New(t)
	now := time.Now().UTC()

	r := B2BiProfile{
		ID:           ptr.String("p-1"),
		Name:         ptr.String("first"),
		BusinessName: ptr.String("Example Corp"),
		CreatedAt:    &now,
	}

	props := r.Properties()
	a.Equal("p-1", props.Get("ID"))
	a.Equal("first", props.Get("Name"))
	a.Equal("Example Corp", props.Get("BusinessName"))
	a.Equal(now.Format(time.RFC3339), props.Get("CreatedAt"))
	a.Equal("first", r.String())
}
