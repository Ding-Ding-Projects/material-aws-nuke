package resources

import (
	"context"
	"testing"
	"time"

	"github.com/gotidy/ptr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"github.com/aws/aws-sdk-go-v2/service/voiceid"
	voiceidtypes "github.com/aws/aws-sdk-go-v2/service/voiceid/types"
)

type mockVoiceIDDomainClient struct {
	mock.Mock
}

func (m *mockVoiceIDDomainClient) ListDomains(ctx context.Context, params *voiceid.ListDomainsInput,
	_ ...func(*voiceid.Options)) (*voiceid.ListDomainsOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*voiceid.ListDomainsOutput), args.Error(1)
}

func (m *mockVoiceIDDomainClient) DeleteDomain(ctx context.Context, params *voiceid.DeleteDomainInput,
	_ ...func(*voiceid.Options)) (*voiceid.DeleteDomainOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*voiceid.DeleteDomainOutput), args.Error(1)
}

func Test_Mock_VoiceIDDomain_List(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockVoiceIDDomainClient)

	mockSvc.On("ListDomains", mock.Anything,
		mock.MatchedBy(func(in *voiceid.ListDomainsInput) bool { return in.NextToken == nil })).
		Return(&voiceid.ListDomainsOutput{
			DomainSummaries: []voiceidtypes.DomainSummary{
				{DomainId: ptr.String("d-1"), Name: ptr.String("one"), DomainStatus: voiceidtypes.DomainStatusActive},
			},
			NextToken: ptr.String(mockNextPageToken),
		}, nil).Once()
	mockSvc.On("ListDomains", mock.Anything,
		mock.MatchedBy(func(in *voiceid.ListDomainsInput) bool {
			return in.NextToken != nil && *in.NextToken == mockNextPageToken
		})).
		Return(&voiceid.ListDomainsOutput{
			DomainSummaries: []voiceidtypes.DomainSummary{
				{DomainId: ptr.String("d-2"), Name: ptr.String("two"), DomainStatus: voiceidtypes.DomainStatusSuspended},
			},
		}, nil).Once()

	lister := VoiceIDDomainLister{mockSvc: mockSvc}
	resources, err := lister.List(context.TODO(), testListerOpts)
	a.Nil(err)
	a.Len(resources, 2)
	a.Equal("one", resources[0].(*VoiceIDDomain).String())
	a.Equal("d-2", *resources[1].(*VoiceIDDomain).ID)
	mockSvc.AssertExpectations(t)
}

func Test_Mock_VoiceIDDomain_Remove(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockVoiceIDDomainClient)

	mockSvc.On("DeleteDomain", mock.Anything, &voiceid.DeleteDomainInput{
		DomainId: ptr.String("d-1"),
	}).Return(&voiceid.DeleteDomainOutput{}, nil)

	r := VoiceIDDomain{svc: mockSvc, ID: ptr.String("d-1"), Name: ptr.String("one")}
	a.Nil(r.Remove(context.TODO()))
	mockSvc.AssertExpectations(t)
}

func Test_Mock_VoiceIDDomain_Properties(t *testing.T) {
	a := assert.New(t)
	now := time.Now().UTC()

	r := VoiceIDDomain{
		ID:        ptr.String("d-1"),
		ARN:       ptr.String("arn:domain/d-1"),
		Name:      ptr.String("one"),
		Status:    "ACTIVE",
		CreatedAt: &now,
	}

	props := r.Properties()
	a.Equal("d-1", props.Get("ID"))
	a.Equal("arn:domain/d-1", props.Get("ARN"))
	a.Equal("one", props.Get("Name"))
	a.Equal("ACTIVE", props.Get("Status"))
	a.Equal(now.Format(time.RFC3339), props.Get("CreatedAt"))
	a.Equal("one", r.String())
}
