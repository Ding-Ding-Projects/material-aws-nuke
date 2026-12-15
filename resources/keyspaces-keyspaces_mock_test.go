package resources

import (
	"context"
	"testing"

	"github.com/gotidy/ptr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"github.com/aws/aws-sdk-go-v2/service/keyspaces"
	keyspacestypes "github.com/aws/aws-sdk-go-v2/service/keyspaces/types"
)

type mockKeyspacesKeyspaceClient struct {
	mock.Mock
}

func (m *mockKeyspacesKeyspaceClient) ListKeyspaces(ctx context.Context, params *keyspaces.ListKeyspacesInput,
	_ ...func(*keyspaces.Options)) (*keyspaces.ListKeyspacesOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*keyspaces.ListKeyspacesOutput), args.Error(1)
}

func (m *mockKeyspacesKeyspaceClient) DeleteKeyspace(ctx context.Context, params *keyspaces.DeleteKeyspaceInput,
	_ ...func(*keyspaces.Options)) (*keyspaces.DeleteKeyspaceOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*keyspaces.DeleteKeyspaceOutput), args.Error(1)
}

func Test_Mock_KeyspacesKeyspace_List(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockKeyspacesKeyspaceClient)

	mockSvc.On("ListKeyspaces", mock.Anything, mock.MatchedBy(func(in *keyspaces.ListKeyspacesInput) bool {
		return in.NextToken == nil
	})).Return(&keyspaces.ListKeyspacesOutput{
		Keyspaces: []keyspacestypes.KeyspaceSummary{
			{KeyspaceName: ptr.String("system"), ReplicationStrategy: keyspacestypes.RsSingleRegion},
			{KeyspaceName: ptr.String("app"), ReplicationStrategy: keyspacestypes.RsSingleRegion},
		},
		NextToken: ptr.String(mockNextPageToken),
	}, nil).Once()
	mockSvc.On("ListKeyspaces", mock.Anything, mock.MatchedBy(func(in *keyspaces.ListKeyspacesInput) bool {
		return in.NextToken != nil && *in.NextToken == mockNextPageToken
	})).Return(&keyspaces.ListKeyspacesOutput{
		Keyspaces: []keyspacestypes.KeyspaceSummary{
			{KeyspaceName: ptr.String("global"), ReplicationStrategy: keyspacestypes.RsMultiRegion},
		},
	}, nil).Once()

	lister := KeyspacesKeyspaceLister{mockSvc: mockSvc}
	resources, err := lister.List(context.TODO(), testListerOpts)
	a.Nil(err)
	a.Len(resources, 3)
	a.NotNil(resources[0].(*KeyspacesKeyspace).Filter())
	a.Nil(resources[1].(*KeyspacesKeyspace).Filter())
	a.Equal("MULTI_REGION", resources[2].(*KeyspacesKeyspace).ReplicationStrategy)
	mockSvc.AssertExpectations(t)
}

func Test_Mock_KeyspacesKeyspace_Remove(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockKeyspacesKeyspaceClient)

	mockSvc.On("DeleteKeyspace", mock.Anything, &keyspaces.DeleteKeyspaceInput{
		KeyspaceName: ptr.String("app"),
	}).Return(&keyspaces.DeleteKeyspaceOutput{}, nil).Once()

	r := KeyspacesKeyspace{svc: mockSvc, Name: ptr.String("app")}
	a.Nil(r.Remove(context.TODO()))
	mockSvc.AssertExpectations(t)
}

func Test_KeyspacesKeyspace_PropertiesAndFilter(t *testing.T) {
	a := assert.New(t)

	r := KeyspacesKeyspace{
		Name:                ptr.String("app"),
		ARN:                 ptr.String("arn:aws:cassandra:us-east-2:012345678901:/keyspace/app/"),
		ReplicationStrategy: "SINGLE_REGION",
	}

	props := r.Properties()
	a.Equal("app", props.Get("Name"))
	a.Equal("SINGLE_REGION", props.Get("ReplicationStrategy"))
	a.Equal("app", r.String())
	a.Nil(r.Filter())

	for _, name := range []string{"system", "system_schema", "system_schema_mcs", "system_multiregion_info"} {
		r.Name = ptr.String(name)
		a.NotNil(r.Filter(), name)
	}

	r.Name = ptr.String("systems_inventory")
	a.Nil(r.Filter())
}
