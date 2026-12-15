package resources

import (
	"context"
	"testing"

	"github.com/gotidy/ptr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"github.com/aws/aws-sdk-go-v2/service/timestreamwrite"
	timestreamwritetypes "github.com/aws/aws-sdk-go-v2/service/timestreamwrite/types"
)

func Test_Mock_TimestreamWriteTable_List(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockTimestreamWriteClient)
	expectTimestreamWriteDatabases(mockSvc)

	mockSvc.On("ListTables", mock.Anything, mock.MatchedBy(func(in *timestreamwrite.ListTablesInput) bool {
		return *in.DatabaseName == "db-1" && in.NextToken == nil
	})).Return(&timestreamwrite.ListTablesOutput{
		Tables: []timestreamwritetypes.Table{{
			DatabaseName: ptr.String("db-1"),
			TableName:    ptr.String("table-1"),
			TableStatus:  timestreamwritetypes.TableStatusActive,
		}},
		NextToken: ptr.String(mockNextPageToken),
	}, nil).Once()
	mockSvc.On("ListTables", mock.Anything, mock.MatchedBy(func(in *timestreamwrite.ListTablesInput) bool {
		return *in.DatabaseName == "db-1" && in.NextToken != nil && *in.NextToken == mockNextPageToken
	})).Return(&timestreamwrite.ListTablesOutput{
		Tables: []timestreamwritetypes.Table{{
			DatabaseName: ptr.String("db-1"),
			TableName:    ptr.String("table-2"),
			TableStatus:  timestreamwritetypes.TableStatusDeleting,
		}},
	}, nil).Once()
	mockSvc.On("ListTables", mock.Anything, mock.MatchedBy(func(in *timestreamwrite.ListTablesInput) bool {
		return *in.DatabaseName == "db-2"
	})).Return(&timestreamwrite.ListTablesOutput{}, nil).Once()

	lister := TimestreamWriteTableLister{mockSvc: mockSvc}
	resources, err := lister.List(context.TODO(), testListerOpts)
	a.Nil(err)
	a.Len(resources, 2)
	a.Nil(resources[0].(*TimestreamWriteTable).Filter())
	a.NotNil(resources[1].(*TimestreamWriteTable).Filter())
	mockSvc.AssertExpectations(t)
}

func Test_Mock_TimestreamWriteTable_Remove(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockTimestreamWriteClient)

	mockSvc.On("DeleteTable", mock.Anything, &timestreamwrite.DeleteTableInput{
		DatabaseName: ptr.String("db-1"),
		TableName:    ptr.String("table-1"),
	}).Return(&timestreamwrite.DeleteTableOutput{}, nil).Once()

	r := TimestreamWriteTable{svc: mockSvc, DatabaseName: ptr.String("db-1"), Name: ptr.String("table-1")}
	a.Nil(r.Remove(context.TODO()))
	mockSvc.AssertExpectations(t)
}

func Test_TimestreamWriteTable_Properties(t *testing.T) {
	a := assert.New(t)

	r := TimestreamWriteTable{
		Name:         ptr.String("table-1"),
		DatabaseName: ptr.String("db-1"),
		Status:       "ACTIVE",
	}

	props := r.Properties()
	a.Equal("table-1", props.Get("Name"))
	a.Equal("db-1", props.Get("DatabaseName"))
	a.Equal("ACTIVE", props.Get("Status"))
	a.Equal("db-1 -> table-1", r.String())
}
