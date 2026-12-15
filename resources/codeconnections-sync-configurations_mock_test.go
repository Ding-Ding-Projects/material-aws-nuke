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

type mockCodeConnectionsSyncConfigurationClient struct {
	mock.Mock
}

func (m *mockCodeConnectionsSyncConfigurationClient) ListRepositoryLinks(ctx context.Context,
	params *codeconnections.ListRepositoryLinksInput,
	_ ...func(*codeconnections.Options)) (*codeconnections.ListRepositoryLinksOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*codeconnections.ListRepositoryLinksOutput), args.Error(1)
}

func (m *mockCodeConnectionsSyncConfigurationClient) ListSyncConfigurations(ctx context.Context,
	params *codeconnections.ListSyncConfigurationsInput,
	_ ...func(*codeconnections.Options)) (*codeconnections.ListSyncConfigurationsOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*codeconnections.ListSyncConfigurationsOutput), args.Error(1)
}

func (m *mockCodeConnectionsSyncConfigurationClient) DeleteSyncConfiguration(ctx context.Context,
	params *codeconnections.DeleteSyncConfigurationInput,
	_ ...func(*codeconnections.Options)) (*codeconnections.DeleteSyncConfigurationOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*codeconnections.DeleteSyncConfigurationOutput), args.Error(1)
}

func Test_Mock_CodeConnectionsSyncConfiguration_List(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockCodeConnectionsSyncConfigurationClient)

	mockSvc.On("ListRepositoryLinks", mock.Anything, mock.Anything).Return(&codeconnections.ListRepositoryLinksOutput{
		RepositoryLinks: []codeconnectionstypes.RepositoryLinkInfo{
			{RepositoryLinkId: ptr.String("link-1")},
			{RepositoryLinkId: ptr.String("link-2")},
		},
	}, nil).Once()

	mockSvc.On("ListSyncConfigurations", mock.Anything, mock.MatchedBy(func(in *codeconnections.ListSyncConfigurationsInput) bool {
		return *in.RepositoryLinkId == "link-1" && in.NextToken == nil &&
			in.SyncType == codeconnectionstypes.SyncConfigurationTypeCfnStackSync
	})).Return(&codeconnections.ListSyncConfigurationsOutput{
		SyncConfigurations: []codeconnectionstypes.SyncConfiguration{
			{ResourceName: ptr.String("stack-a"), SyncType: codeconnectionstypes.SyncConfigurationTypeCfnStackSync,
				RepositoryLinkId: ptr.String("link-1"), Branch: ptr.String("main")},
		},
		NextToken: ptr.String(mockNextPageToken),
	}, nil).Once()

	mockSvc.On("ListSyncConfigurations", mock.Anything, mock.MatchedBy(func(in *codeconnections.ListSyncConfigurationsInput) bool {
		return *in.RepositoryLinkId == "link-1" && in.NextToken != nil && *in.NextToken == mockNextPageToken
	})).Return(&codeconnections.ListSyncConfigurationsOutput{
		SyncConfigurations: []codeconnectionstypes.SyncConfiguration{
			{ResourceName: ptr.String("stack-b"), SyncType: codeconnectionstypes.SyncConfigurationTypeCfnStackSync,
				RepositoryLinkId: ptr.String("link-1")},
		},
	}, nil).Once()

	mockSvc.On("ListSyncConfigurations", mock.Anything, mock.MatchedBy(func(in *codeconnections.ListSyncConfigurationsInput) bool {
		return *in.RepositoryLinkId == "link-2"
	})).Return(&codeconnections.ListSyncConfigurationsOutput{}, nil).Once()

	lister := CodeConnectionsSyncConfigurationLister{mockSvc: mockSvc}
	resources, err := lister.List(context.TODO(), testListerOpts)
	a.Nil(err)
	a.Len(resources, 2)

	first := resources[0].(*CodeConnectionsSyncConfiguration)
	a.Equal("stack-a", first.String())
	a.Equal("CFN_STACK_SYNC", first.SyncType)
	a.Equal("main", *first.Branch)
	a.Equal("stack-b", resources[1].(*CodeConnectionsSyncConfiguration).String())
	mockSvc.AssertExpectations(t)
}

func Test_Mock_CodeConnectionsSyncConfiguration_Remove(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockCodeConnectionsSyncConfigurationClient)

	mockSvc.On("DeleteSyncConfiguration", mock.Anything, &codeconnections.DeleteSyncConfigurationInput{
		ResourceName: ptr.String("stack-a"),
		SyncType:     codeconnectionstypes.SyncConfigurationTypeCfnStackSync,
	}).Return(&codeconnections.DeleteSyncConfigurationOutput{}, nil)

	r := CodeConnectionsSyncConfiguration{svc: mockSvc, ResourceName: ptr.String("stack-a"), SyncType: "CFN_STACK_SYNC"}
	a.Nil(r.Remove(context.TODO()))
	mockSvc.AssertExpectations(t)
}

func Test_CodeConnectionsSyncConfiguration_Properties(t *testing.T) {
	a := assert.New(t)

	r := CodeConnectionsSyncConfiguration{
		ResourceName:     ptr.String("stack-a"),
		SyncType:         "CFN_STACK_SYNC",
		RepositoryLinkID: ptr.String("link-1"),
		RepositoryName:   ptr.String("infra"),
		Branch:           ptr.String("main"),
	}

	props := r.Properties()
	a.Equal("stack-a", props.Get("ResourceName"))
	a.Equal("CFN_STACK_SYNC", props.Get("SyncType"))
	a.Equal("link-1", props.Get("RepositoryLinkID"))
	a.Equal("infra", props.Get("RepositoryName"))
	a.Equal("main", props.Get("Branch"))
	a.Equal("stack-a", r.String())
}
