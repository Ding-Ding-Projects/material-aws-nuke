package resources

import (
	"context"
	"testing"
	"time"

	"github.com/gotidy/ptr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"github.com/aws/aws-sdk-go-v2/service/timestreamwrite"
	timestreamwritetypes "github.com/aws/aws-sdk-go-v2/service/timestreamwrite/types"
)

// mockTimestreamWriteClient implements the client interfaces of the Timestream Write resources.
type mockTimestreamWriteClient struct {
	mock.Mock
}

func (m *mockTimestreamWriteClient) ListDatabases(ctx context.Context, params *timestreamwrite.ListDatabasesInput,
	_ ...func(*timestreamwrite.Options)) (*timestreamwrite.ListDatabasesOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*timestreamwrite.ListDatabasesOutput), args.Error(1)
}

func (m *mockTimestreamWriteClient) DeleteDatabase(ctx context.Context, params *timestreamwrite.DeleteDatabaseInput,
	_ ...func(*timestreamwrite.Options)) (*timestreamwrite.DeleteDatabaseOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*timestreamwrite.DeleteDatabaseOutput), args.Error(1)
}

func (m *mockTimestreamWriteClient) ListTables(ctx context.Context, params *timestreamwrite.ListTablesInput,
	_ ...func(*timestreamwrite.Options)) (*timestreamwrite.ListTablesOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*timestreamwrite.ListTablesOutput), args.Error(1)
}

func (m *mockTimestreamWriteClient) DeleteTable(ctx context.Context, params *timestreamwrite.DeleteTableInput,
	_ ...func(*timestreamwrite.Options)) (*timestreamwrite.DeleteTableOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*timestreamwrite.DeleteTableOutput), args.Error(1)
}

func expectTimestreamWriteDatabases(mockSvc *mockTimestreamWriteClient) {
	mockSvc.On("ListDatabases", mock.Anything, mock.MatchedBy(func(in *timestreamwrite.ListDatabasesInput) bool {
		return in.NextToken == nil
	})).Return(&timestreamwrite.ListDatabasesOutput{
		Databases: []timestreamwritetypes.Database{{
			DatabaseName: ptr.String("db-1"),
			TableCount:   2,
		}},
		NextToken: ptr.String(mockNextPageToken),
	}, nil).Once()
	mockSvc.On("ListDatabases", mock.Anything, mock.MatchedBy(func(in *timestreamwrite.ListDatabasesInput) bool {
		return in.NextToken != nil && *in.NextToken == mockNextPageToken
	})).Return(&timestreamwrite.ListDatabasesOutput{
		Databases: []timestreamwritetypes.Database{{
			DatabaseName: ptr.String("db-2"),
		}},
	}, nil).Once()
}

func Test_Mock_TimestreamWriteDatabase_List(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockTimestreamWriteClient)
	expectTimestreamWriteDatabases(mockSvc)

	lister := TimestreamWriteDatabaseLister{mockSvc: mockSvc}
	resources, err := lister.List(context.TODO(), testListerOpts)
	a.Nil(err)
	a.Len(resources, 2)
	a.Equal(int64(2), resources[0].(*TimestreamWriteDatabase).TableCount)
	a.Equal("db-2", *resources[1].(*TimestreamWriteDatabase).Name)
	mockSvc.AssertExpectations(t)
}

func Test_Mock_TimestreamWriteDatabase_Remove(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockTimestreamWriteClient)

	mockSvc.On("DeleteDatabase", mock.Anything, &timestreamwrite.DeleteDatabaseInput{
		DatabaseName: ptr.String("db-1"),
	}).Return(&timestreamwrite.DeleteDatabaseOutput{}, nil).Once()

	r := TimestreamWriteDatabase{svc: mockSvc, Name: ptr.String("db-1")}
	a.Nil(r.Remove(context.TODO()))
	mockSvc.AssertExpectations(t)
}

func Test_TimestreamWriteDatabase_Properties(t *testing.T) {
	a := assert.New(t)
	created := time.Now()

	r := TimestreamWriteDatabase{
		Name:         ptr.String("db-1"),
		ARN:          ptr.String("arn:aws:timestream:us-east-2:012345678901:database/db-1"),
		TableCount:   4,
		CreationTime: &created,
	}

	props := r.Properties()
	a.Equal("db-1", props.Get("Name"))
	a.Equal("4", props.Get("TableCount"))
	a.Equal(created.Format(time.RFC3339), props.Get("CreationTime"))
	a.Equal("db-1", r.String())
}
