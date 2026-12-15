package resources

import (
	"context"
	"testing"

	"github.com/gotidy/ptr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"github.com/aws/aws-sdk-go-v2/service/codeconnections"
	codeconnectionstypes "github.com/aws/aws-sdk-go-v2/service/codeconnections/types"
)

type mockCodeConnectionsRepositoryLinkClient struct {
	mock.Mock
}

func (m *mockCodeConnectionsRepositoryLinkClient) ListRepositoryLinks(ctx context.Context,
	params *codeconnections.ListRepositoryLinksInput,
	_ ...func(*codeconnections.Options)) (*codeconnections.ListRepositoryLinksOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*codeconnections.ListRepositoryLinksOutput), args.Error(1)
}

func (m *mockCodeConnectionsRepositoryLinkClient) DeleteRepositoryLink(ctx context.Context,
	params *codeconnections.DeleteRepositoryLinkInput,
	_ ...func(*codeconnections.Options)) (*codeconnections.DeleteRepositoryLinkOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*codeconnections.DeleteRepositoryLinkOutput), args.Error(1)
}

func Test_Mock_CodeConnectionsRepositoryLink_List(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockCodeConnectionsRepositoryLinkClient)

	mockSvc.On("ListRepositoryLinks", mock.Anything, mock.MatchedBy(func(in *codeconnections.ListRepositoryLinksInput) bool {
		return in.NextToken == nil
	})).Return(&codeconnections.ListRepositoryLinksOutput{
		RepositoryLinks: []codeconnectionstypes.RepositoryLinkInfo{
			{RepositoryLinkId: ptr.String("link-1"), OwnerId: ptr.String("example-org"),
				RepositoryName: ptr.String("infra"), ProviderType: codeconnectionstypes.ProviderTypeGithub},
		},
		NextToken: ptr.String(mockNextPageToken),
	}, nil).Once()

	mockSvc.On("ListRepositoryLinks", mock.Anything, mock.MatchedBy(func(in *codeconnections.ListRepositoryLinksInput) bool {
		return in.NextToken != nil && *in.NextToken == mockNextPageToken
	})).Return(&codeconnections.ListRepositoryLinksOutput{
		RepositoryLinks: []codeconnectionstypes.RepositoryLinkInfo{
			{RepositoryLinkId: ptr.String("link-2")},
		},
	}, nil).Once()

	lister := CodeConnectionsRepositoryLinkLister{mockSvc: mockSvc}
	resources, err := lister.List(context.TODO(), testListerOpts)
	a.Nil(err)
	a.Len(resources, 2)
	a.Equal("example-org/infra", resources[0].(*CodeConnectionsRepositoryLink).String())
	a.Equal("GitHub", resources[0].(*CodeConnectionsRepositoryLink).ProviderType)
	a.Equal("link-2", resources[1].(*CodeConnectionsRepositoryLink).String())
	mockSvc.AssertExpectations(t)
}

func Test_Mock_CodeConnectionsRepositoryLink_Remove(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockCodeConnectionsRepositoryLinkClient)

	mockSvc.On("DeleteRepositoryLink", mock.Anything, &codeconnections.DeleteRepositoryLinkInput{
		RepositoryLinkId: ptr.String("link-1"),
	}).Return(&codeconnections.DeleteRepositoryLinkOutput{}, nil)

	r := CodeConnectionsRepositoryLink{svc: mockSvc, ID: ptr.String("link-1")}
	a.Nil(r.Remove(context.TODO()))
	mockSvc.AssertExpectations(t)
}

func Test_CodeConnectionsRepositoryLink_Properties(t *testing.T) {
	a := assert.New(t)

	r := CodeConnectionsRepositoryLink{
		ID:             ptr.String("link-1"),
		ConnectionArn:  ptr.String("arn:aws:codeconnections:us-east-1:123456789012:connection/conn-1"),
		OwnerID:        ptr.String("example-org"),
		RepositoryName: ptr.String("infra"),
		ProviderType:   "GitHub",
	}

	props := r.Properties()
	a.Equal("link-1", props.Get("ID"))
	a.Equal("arn:aws:codeconnections:us-east-1:123456789012:connection/conn-1", props.Get("ConnectionArn"))
	a.Equal("example-org", props.Get("OwnerID"))
	a.Equal("infra", props.Get("RepositoryName"))
	a.Equal("GitHub", props.Get("ProviderType"))
	a.Equal("example-org/infra", r.String())
}
