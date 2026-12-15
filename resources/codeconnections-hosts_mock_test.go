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

type mockCodeConnectionsHostClient struct {
	mock.Mock
}

func (m *mockCodeConnectionsHostClient) ListHosts(ctx context.Context, params *codeconnections.ListHostsInput,
	_ ...func(*codeconnections.Options)) (*codeconnections.ListHostsOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*codeconnections.ListHostsOutput), args.Error(1)
}

func (m *mockCodeConnectionsHostClient) DeleteHost(ctx context.Context, params *codeconnections.DeleteHostInput,
	_ ...func(*codeconnections.Options)) (*codeconnections.DeleteHostOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*codeconnections.DeleteHostOutput), args.Error(1)
}

func Test_Mock_CodeConnectionsHost_List(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockCodeConnectionsHostClient)

	mockSvc.On("ListHosts", mock.Anything, mock.MatchedBy(func(in *codeconnections.ListHostsInput) bool {
		return in.NextToken == nil
	})).Return(&codeconnections.ListHostsOutput{
		Hosts: []codeconnectionstypes.Host{
			{HostArn: ptr.String("arn:aws:codeconnections:us-east-1:123456789012:host/ghe-1"), Name: ptr.String("ghe"),
				ProviderType:     codeconnectionstypes.ProviderTypeGithubEnterpriseServer,
				ProviderEndpoint: ptr.String("https://ghe.example.internal"), Status: ptr.String("AVAILABLE")},
		},
		NextToken: ptr.String(mockNextPageToken),
	}, nil).Once()

	mockSvc.On("ListHosts", mock.Anything, mock.MatchedBy(func(in *codeconnections.ListHostsInput) bool {
		return in.NextToken != nil && *in.NextToken == mockNextPageToken
	})).Return(&codeconnections.ListHostsOutput{
		Hosts: []codeconnectionstypes.Host{
			{HostArn: ptr.String("arn:aws:codeconnections:us-east-1:123456789012:host/gl-1"), Name: ptr.String("gitlab"),
				ProviderType: codeconnectionstypes.ProviderTypeGitlabSelfManaged, Status: ptr.String("PENDING")},
		},
	}, nil).Once()

	lister := CodeConnectionsHostLister{mockSvc: mockSvc}
	resources, err := lister.List(context.TODO(), testListerOpts)
	a.Nil(err)
	a.Len(resources, 2)

	first := resources[0].(*CodeConnectionsHost)
	a.Equal("ghe", first.String())
	a.Equal("GitHubEnterpriseServer", first.ProviderType)
	a.Equal("gitlab", resources[1].(*CodeConnectionsHost).String())
	mockSvc.AssertExpectations(t)
}

func Test_Mock_CodeConnectionsHost_Remove(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockCodeConnectionsHostClient)

	arn := "arn:aws:codeconnections:us-east-1:123456789012:host/ghe-1"
	mockSvc.On("DeleteHost", mock.Anything, &codeconnections.DeleteHostInput{
		HostArn: ptr.String(arn),
	}).Return(&codeconnections.DeleteHostOutput{}, nil)

	r := CodeConnectionsHost{svc: mockSvc, ARN: ptr.String(arn), Name: ptr.String("ghe")}
	a.Nil(r.Remove(context.TODO()))
	mockSvc.AssertExpectations(t)
}

func Test_CodeConnectionsHost_Filter(t *testing.T) {
	a := assert.New(t)

	available := CodeConnectionsHost{Name: ptr.String("ghe"), Status: ptr.String("AVAILABLE")}
	a.Nil(available.Filter())

	deleting := CodeConnectionsHost{Name: ptr.String("ghe"), Status: ptr.String("VPC_CONFIG_DELETING")}
	a.NotNil(deleting.Filter())
}

func Test_CodeConnectionsHost_Properties(t *testing.T) {
	a := assert.New(t)

	r := CodeConnectionsHost{
		ARN:              ptr.String("arn:aws:codeconnections:us-east-1:123456789012:host/ghe-1"),
		Name:             ptr.String("ghe"),
		ProviderType:     "GitHubEnterpriseServer",
		ProviderEndpoint: ptr.String("https://ghe.example.internal"),
		Status:           ptr.String("AVAILABLE"),
	}

	props := r.Properties()
	a.Equal("arn:aws:codeconnections:us-east-1:123456789012:host/ghe-1", props.Get("ARN"))
	a.Equal("ghe", props.Get("Name"))
	a.Equal("GitHubEnterpriseServer", props.Get("ProviderType"))
	a.Equal("https://ghe.example.internal", props.Get("ProviderEndpoint"))
	a.Equal("AVAILABLE", props.Get("Status"))
	a.Equal("ghe", r.String())
}
