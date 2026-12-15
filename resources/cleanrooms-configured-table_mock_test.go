package resources

import (
	"context"
	"testing"
	"time"

	"github.com/gotidy/ptr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/cleanrooms"
	cleanroomstypes "github.com/aws/aws-sdk-go-v2/service/cleanrooms/types"
)

type mockCleanRoomsConfiguredTableClient struct {
	mock.Mock
}

func (m *mockCleanRoomsConfiguredTableClient) ListConfiguredTables(ctx context.Context,
	params *cleanrooms.ListConfiguredTablesInput, _ ...func(*cleanrooms.Options),
) (*cleanrooms.ListConfiguredTablesOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*cleanrooms.ListConfiguredTablesOutput), args.Error(1)
}

func (m *mockCleanRoomsConfiguredTableClient) ListTagsForResource(ctx context.Context,
	params *cleanrooms.ListTagsForResourceInput, _ ...func(*cleanrooms.Options),
) (*cleanrooms.ListTagsForResourceOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*cleanrooms.ListTagsForResourceOutput), args.Error(1)
}

func (m *mockCleanRoomsConfiguredTableClient) DeleteConfiguredTable(ctx context.Context,
	params *cleanrooms.DeleteConfiguredTableInput, _ ...func(*cleanrooms.Options),
) (*cleanrooms.DeleteConfiguredTableOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*cleanrooms.DeleteConfiguredTableOutput), args.Error(1)
}

func Test_CleanRoomsConfiguredTable_Properties(t *testing.T) {
	a := assert.New(t)
	now := time.Now().UTC().Truncate(time.Second)

	r := &CleanRoomsConfiguredTable{
		ID:             ptr.String("crct-id"),
		ARN:            ptr.String("crct-arn"),
		Name:           ptr.String("crct-name"),
		TableType:      "crct-table-type",
		AnalysisMethod: "crct-analysis-method",
		CreatedAt:      &now,
		Tags:           map[string]string{"crct-tag": "crct-tag-value"},
	}

	props := r.Properties()

	a.Equal("crct-id", props.Get("ID"))
	a.Equal("crct-arn", props.Get("ARN"))
	a.Equal("crct-name", props.Get("Name"))
	a.Equal("crct-table-type", props.Get("TableType"))
	a.Equal("crct-analysis-method", props.Get("AnalysisMethod"))
	a.Equal(now.Format(time.RFC3339), props.Get("CreatedAt"))
	a.Equal("crct-tag-value", props.Get("tag:crct-tag"))
}

func Test_CleanRoomsConfiguredTable_String(t *testing.T) {
	a := assert.New(t)

	r := &CleanRoomsConfiguredTable{
		Name: ptr.String("crct-name-string"),
	}

	a.Equal("crct-name-string", r.String())
}

func Test_Mock_CleanRoomsConfiguredTable_Remove(t *testing.T) {
	a := assert.New(t)

	mockSvc := new(mockCleanRoomsConfiguredTableClient)

	r := &CleanRoomsConfiguredTable{
		svc: mockSvc,
		ID:  ptr.String("crct-id-remove"),
	}

	mockSvc.On("DeleteConfiguredTable", mock.Anything, &cleanrooms.DeleteConfiguredTableInput{
		ConfiguredTableIdentifier: ptr.String("crct-id-remove"),
	}).Return(&cleanrooms.DeleteConfiguredTableOutput{}, nil).Once()

	err := r.Remove(context.TODO())
	a.NoError(err)
	mockSvc.AssertExpectations(t)
}

func Test_Mock_CleanRoomsConfiguredTable_List(t *testing.T) {
	a := assert.New(t)
	tagKey := "crct-tag"
	tagValue := "crct-tag-value"
	now := time.Now().UTC().Truncate(time.Second)

	mockSvc := new(mockCleanRoomsConfiguredTableClient)

	firstPage := mock.MatchedBy(func(in *cleanrooms.ListConfiguredTablesInput) bool {
		return in.NextToken == nil
	})
	secondPage := mock.MatchedBy(func(in *cleanrooms.ListConfiguredTablesInput) bool {
		return aws.ToString(in.NextToken) == "crct-page-2"
	})

	page1 := &cleanrooms.ListConfiguredTablesOutput{
		ConfiguredTableSummaries: []cleanroomstypes.ConfiguredTableSummary{
			{
				Id:             ptr.String("crct-id-0"),
				Arn:            ptr.String("crct-arn-0"),
				Name:           ptr.String("crct-name-0"),
				TableType:      "crct-table-type-0",
				AnalysisMethod: "crct-analysis-method-0",
				CreateTime:     &now,
			},
		},
		NextToken: ptr.String("crct-page-2"),
	}
	mockSvc.On("ListConfiguredTables", mock.Anything, firstPage).Return(page1, nil).Once()

	page2 := &cleanrooms.ListConfiguredTablesOutput{
		ConfiguredTableSummaries: []cleanroomstypes.ConfiguredTableSummary{
			{
				Id:             ptr.String("crct-id-1"),
				Arn:            ptr.String("crct-arn-1"),
				Name:           ptr.String("crct-name-1"),
				TableType:      "crct-table-type-1",
				AnalysisMethod: "crct-analysis-method-1",
				CreateTime:     &now,
			},
		},
	}
	mockSvc.On("ListConfiguredTables", mock.Anything, secondPage).Return(page2, nil).Once()

	mockSvc.On("ListTagsForResource", mock.Anything, mock.Anything).Return(&cleanrooms.ListTagsForResourceOutput{
		Tags: map[string]string{tagKey: tagValue},
	}, nil)

	lister := CleanRoomsConfiguredTableLister{mockSvc: mockSvc}

	resources, err := lister.List(context.TODO(), testListerOpts)
	a.NoError(err)
	a.Len(resources, 2)

	r := resources[0].(*CleanRoomsConfiguredTable)
	a.Equal("crct-id-0", aws.ToString(r.ID))
	a.Equal("crct-arn-0", aws.ToString(r.ARN))
	a.Equal("crct-name-0", aws.ToString(r.Name))
	a.Equal("crct-table-type-0", r.TableType)
	a.Equal("crct-analysis-method-0", r.AnalysisMethod)
	a.Equal(now, *r.CreatedAt)
	a.Equal(tagValue, r.Tags[tagKey])

	r = resources[1].(*CleanRoomsConfiguredTable)
	a.Equal("crct-id-1", aws.ToString(r.ID))
	a.Equal("crct-arn-1", aws.ToString(r.ARN))
	a.Equal("crct-name-1", aws.ToString(r.Name))
	a.Equal("crct-table-type-1", r.TableType)
	a.Equal("crct-analysis-method-1", r.AnalysisMethod)
	a.Equal(now, *r.CreatedAt)
	a.Equal(tagValue, r.Tags[tagKey])

	mockSvc.AssertExpectations(t)
}
