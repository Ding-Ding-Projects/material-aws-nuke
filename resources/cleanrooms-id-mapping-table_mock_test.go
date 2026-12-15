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

type mockCleanRoomsIDMappingTableClient struct {
	mock.Mock
}

func (m *mockCleanRoomsIDMappingTableClient) ListMemberships(ctx context.Context,
	params *cleanrooms.ListMembershipsInput, _ ...func(*cleanrooms.Options),
) (*cleanrooms.ListMembershipsOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*cleanrooms.ListMembershipsOutput), args.Error(1)
}

//nolint:staticcheck // the method name has to match the AWS SDK operation
func (m *mockCleanRoomsIDMappingTableClient) ListIdMappingTables(ctx context.Context,
	params *cleanrooms.ListIdMappingTablesInput, _ ...func(*cleanrooms.Options),
) (*cleanrooms.ListIdMappingTablesOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*cleanrooms.ListIdMappingTablesOutput), args.Error(1)
}

func (m *mockCleanRoomsIDMappingTableClient) ListTagsForResource(ctx context.Context,
	params *cleanrooms.ListTagsForResourceInput, _ ...func(*cleanrooms.Options),
) (*cleanrooms.ListTagsForResourceOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*cleanrooms.ListTagsForResourceOutput), args.Error(1)
}

//nolint:staticcheck // the method name has to match the AWS SDK operation
func (m *mockCleanRoomsIDMappingTableClient) DeleteIdMappingTable(ctx context.Context,
	params *cleanrooms.DeleteIdMappingTableInput, _ ...func(*cleanrooms.Options),
) (*cleanrooms.DeleteIdMappingTableOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*cleanrooms.DeleteIdMappingTableOutput), args.Error(1)
}

func Test_CleanRoomsIDMappingTable_Properties(t *testing.T) {
	a := assert.New(t)
	now := time.Now().UTC().Truncate(time.Second)

	r := &CleanRoomsIDMappingTable{
		ID:              ptr.String("crimt-id"),
		ARN:             ptr.String("crimt-arn"),
		Name:            ptr.String("crimt-name"),
		MembershipID:    ptr.String("crimt-membership-id"),
		CollaborationID: ptr.String("crimt-collaboration-id"),
		CreatedAt:       &now,
		Tags:            map[string]string{"crimt-tag": "crimt-tag-value"},
	}

	props := r.Properties()

	a.Equal("crimt-id", props.Get("ID"))
	a.Equal("crimt-arn", props.Get("ARN"))
	a.Equal("crimt-name", props.Get("Name"))
	a.Equal("crimt-membership-id", props.Get("MembershipID"))
	a.Equal("crimt-collaboration-id", props.Get("CollaborationID"))
	a.Equal(now.Format(time.RFC3339), props.Get("CreatedAt"))
	a.Equal("crimt-tag-value", props.Get("tag:crimt-tag"))
}

func Test_CleanRoomsIDMappingTable_String(t *testing.T) {
	a := assert.New(t)

	r := &CleanRoomsIDMappingTable{
		Name: ptr.String("crimt-name-string"),
	}

	a.Equal("crimt-name-string", r.String())
}

func Test_Mock_CleanRoomsIDMappingTable_Remove(t *testing.T) {
	a := assert.New(t)

	mockSvc := new(mockCleanRoomsIDMappingTableClient)

	r := &CleanRoomsIDMappingTable{
		svc:          mockSvc,
		ID:           ptr.String("crimt-id-remove"),
		MembershipID: ptr.String("crimt-membership-id-remove"),
	}

	mockSvc.On("DeleteIdMappingTable", mock.Anything, &cleanrooms.DeleteIdMappingTableInput{
		IdMappingTableIdentifier: ptr.String("crimt-id-remove"),
		MembershipIdentifier:     ptr.String("crimt-membership-id-remove"),
	}).Return(&cleanrooms.DeleteIdMappingTableOutput{}, nil).Once()

	err := r.Remove(context.TODO())
	a.NoError(err)
	mockSvc.AssertExpectations(t)
}

func Test_Mock_CleanRoomsIDMappingTable_List(t *testing.T) {
	a := assert.New(t)
	parentID := "crimt-parent"
	tagKey := "crimt-tag"
	tagValue := "crimt-tag-value"
	now := time.Now().UTC().Truncate(time.Second)

	mockSvc := new(mockCleanRoomsIDMappingTableClient)

	mockSvc.On("ListMemberships", mock.Anything, mock.Anything).Return(&cleanrooms.ListMembershipsOutput{
		MembershipSummaries: []cleanroomstypes.MembershipSummary{
			{Id: ptr.String(parentID), Status: cleanroomstypes.MembershipStatusActive},
			{Id: ptr.String("crimt-parent-removed"), Status: cleanroomstypes.MembershipStatusRemoved},
		},
	}, nil).Once()

	firstPage := mock.MatchedBy(func(in *cleanrooms.ListIdMappingTablesInput) bool {
		return in.NextToken == nil && aws.ToString(in.MembershipIdentifier) == parentID
	})
	secondPage := mock.MatchedBy(func(in *cleanrooms.ListIdMappingTablesInput) bool {
		return aws.ToString(in.NextToken) == "crimt-page-2" && aws.ToString(in.MembershipIdentifier) == parentID
	})

	page1 := &cleanrooms.ListIdMappingTablesOutput{
		IdMappingTableSummaries: []cleanroomstypes.IdMappingTableSummary{
			{
				Id:              ptr.String("crimt-id-0"),
				Arn:             ptr.String("crimt-arn-0"),
				Name:            ptr.String("crimt-name-0"),
				MembershipId:    ptr.String("crimt-membership-id-0"),
				CollaborationId: ptr.String("crimt-collaboration-id-0"),
				CreateTime:      &now,
			},
		},
		NextToken: ptr.String("crimt-page-2"),
	}
	mockSvc.On("ListIdMappingTables", mock.Anything, firstPage).Return(page1, nil).Once()

	page2 := &cleanrooms.ListIdMappingTablesOutput{
		IdMappingTableSummaries: []cleanroomstypes.IdMappingTableSummary{
			{
				Id:              ptr.String("crimt-id-1"),
				Arn:             ptr.String("crimt-arn-1"),
				Name:            ptr.String("crimt-name-1"),
				MembershipId:    ptr.String("crimt-membership-id-1"),
				CollaborationId: ptr.String("crimt-collaboration-id-1"),
				CreateTime:      &now,
			},
		},
	}
	mockSvc.On("ListIdMappingTables", mock.Anything, secondPage).Return(page2, nil).Once()

	mockSvc.On("ListTagsForResource", mock.Anything, mock.Anything).Return(&cleanrooms.ListTagsForResourceOutput{
		Tags: map[string]string{tagKey: tagValue},
	}, nil)

	lister := CleanRoomsIDMappingTableLister{mockSvc: mockSvc}

	resources, err := lister.List(context.TODO(), testListerOpts)
	a.NoError(err)
	a.Len(resources, 2)

	r := resources[0].(*CleanRoomsIDMappingTable)
	a.Equal("crimt-id-0", aws.ToString(r.ID))
	a.Equal("crimt-arn-0", aws.ToString(r.ARN))
	a.Equal("crimt-name-0", aws.ToString(r.Name))
	a.Equal("crimt-membership-id-0", aws.ToString(r.MembershipID))
	a.Equal("crimt-collaboration-id-0", aws.ToString(r.CollaborationID))
	a.Equal(now, *r.CreatedAt)
	a.Equal(tagValue, r.Tags[tagKey])

	r = resources[1].(*CleanRoomsIDMappingTable)
	a.Equal("crimt-id-1", aws.ToString(r.ID))
	a.Equal("crimt-arn-1", aws.ToString(r.ARN))
	a.Equal("crimt-name-1", aws.ToString(r.Name))
	a.Equal("crimt-membership-id-1", aws.ToString(r.MembershipID))
	a.Equal("crimt-collaboration-id-1", aws.ToString(r.CollaborationID))
	a.Equal(now, *r.CreatedAt)
	a.Equal(tagValue, r.Tags[tagKey])

	mockSvc.AssertExpectations(t)
}
