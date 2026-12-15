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

type mockCleanRoomsMembershipClient struct {
	mock.Mock
}

func (m *mockCleanRoomsMembershipClient) ListMemberships(ctx context.Context,
	params *cleanrooms.ListMembershipsInput, _ ...func(*cleanrooms.Options),
) (*cleanrooms.ListMembershipsOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*cleanrooms.ListMembershipsOutput), args.Error(1)
}

func (m *mockCleanRoomsMembershipClient) ListTagsForResource(ctx context.Context,
	params *cleanrooms.ListTagsForResourceInput, _ ...func(*cleanrooms.Options),
) (*cleanrooms.ListTagsForResourceOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*cleanrooms.ListTagsForResourceOutput), args.Error(1)
}

func (m *mockCleanRoomsMembershipClient) DeleteMembership(ctx context.Context,
	params *cleanrooms.DeleteMembershipInput, _ ...func(*cleanrooms.Options),
) (*cleanrooms.DeleteMembershipOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*cleanrooms.DeleteMembershipOutput), args.Error(1)
}

func Test_CleanRoomsMembership_Properties(t *testing.T) {
	a := assert.New(t)
	now := time.Now().UTC().Truncate(time.Second)

	r := &CleanRoomsMembership{
		ID:                            ptr.String("crm-id"),
		ARN:                           ptr.String("crm-arn"),
		CollaborationID:               ptr.String("crm-collaboration-id"),
		CollaborationName:             ptr.String("crm-collaboration-name"),
		CollaborationCreatorAccountID: ptr.String("crm-collaboration-creator-account-id"),
		Status:                        "crm-status",
		CreatedAt:                     &now,
		accountID:                     ptr.String("crm-account-id"),
		Tags:                          map[string]string{"crm-tag": "crm-tag-value"},
	}

	props := r.Properties()

	a.Equal("crm-id", props.Get("ID"))
	a.Equal("crm-arn", props.Get("ARN"))
	a.Equal("crm-collaboration-id", props.Get("CollaborationID"))
	a.Equal("crm-collaboration-name", props.Get("CollaborationName"))
	a.Equal("crm-collaboration-creator-account-id", props.Get("CollaborationCreatorAccountID"))
	a.Equal("crm-status", props.Get("Status"))
	a.Equal(now.Format(time.RFC3339), props.Get("CreatedAt"))
	a.Equal("crm-tag-value", props.Get("tag:crm-tag"))
}

func Test_CleanRoomsMembership_String(t *testing.T) {
	a := assert.New(t)

	r := &CleanRoomsMembership{
		CollaborationName: ptr.String("crm-collaboration-name-string"),
	}

	a.Equal("crm-collaboration-name-string", r.String())
}

func Test_CleanRoomsMembership_Filter_NotFiltered(t *testing.T) {
	a := assert.New(t)

	r := &CleanRoomsMembership{
		Status:                        string(cleanroomstypes.MembershipStatusActive),
		CollaborationCreatorAccountID: ptr.String("111111111111"),
		accountID:                     testListerOpts.AccountID,
	}

	err := r.Filter()
	a.NoError(err)
}

func Test_CleanRoomsMembership_Filter_Filtered1(t *testing.T) {
	a := assert.New(t)

	r := &CleanRoomsMembership{
		Status:                        string(cleanroomstypes.MembershipStatusRemoved),
		CollaborationCreatorAccountID: ptr.String("222222222222"),
		accountID:                     testListerOpts.AccountID,
	}

	err := r.Filter()
	a.Error(err)
	a.Contains(err.Error(), "no longer active")
}

func Test_CleanRoomsMembership_Filter_Filtered2(t *testing.T) {
	a := assert.New(t)

	r := &CleanRoomsMembership{
		Status:                        string(cleanroomstypes.MembershipStatusActive),
		CollaborationCreatorAccountID: testListerOpts.AccountID,
		accountID:                     testListerOpts.AccountID,
	}

	err := r.Filter()
	a.Error(err)
	a.Contains(err.Error(), "removed with the collaboration")
}

func Test_Mock_CleanRoomsMembership_Remove(t *testing.T) {
	a := assert.New(t)

	mockSvc := new(mockCleanRoomsMembershipClient)

	r := &CleanRoomsMembership{
		svc: mockSvc,
		ID:  ptr.String("crm-id-remove"),
	}

	mockSvc.On("DeleteMembership", mock.Anything, &cleanrooms.DeleteMembershipInput{
		MembershipIdentifier: ptr.String("crm-id-remove"),
	}).Return(&cleanrooms.DeleteMembershipOutput{}, nil).Once()

	err := r.Remove(context.TODO())
	a.NoError(err)
	mockSvc.AssertExpectations(t)
}

func Test_Mock_CleanRoomsMembership_List(t *testing.T) {
	a := assert.New(t)
	tagKey := "crm-tag"
	tagValue := "crm-tag-value"
	now := time.Now().UTC().Truncate(time.Second)

	mockSvc := new(mockCleanRoomsMembershipClient)

	firstPage := mock.MatchedBy(func(in *cleanrooms.ListMembershipsInput) bool {
		return in.NextToken == nil
	})
	secondPage := mock.MatchedBy(func(in *cleanrooms.ListMembershipsInput) bool {
		return aws.ToString(in.NextToken) == "crm-page-2"
	})

	page1 := &cleanrooms.ListMembershipsOutput{
		MembershipSummaries: []cleanroomstypes.MembershipSummary{
			{
				Id:                            ptr.String("crm-id-0"),
				Arn:                           ptr.String("crm-arn-0"),
				CollaborationId:               ptr.String("crm-collaboration-id-0"),
				CollaborationName:             ptr.String("crm-collaboration-name-0"),
				CollaborationCreatorAccountId: ptr.String("crm-collaboration-creator-account-id-0"),
				Status:                        "crm-status-0",
				CreateTime:                    &now,
			},
		},
		NextToken: ptr.String("crm-page-2"),
	}
	mockSvc.On("ListMemberships", mock.Anything, firstPage).Return(page1, nil).Once()

	page2 := &cleanrooms.ListMembershipsOutput{
		MembershipSummaries: []cleanroomstypes.MembershipSummary{
			{
				Id:                            ptr.String("crm-id-1"),
				Arn:                           ptr.String("crm-arn-1"),
				CollaborationId:               ptr.String("crm-collaboration-id-1"),
				CollaborationName:             ptr.String("crm-collaboration-name-1"),
				CollaborationCreatorAccountId: ptr.String("crm-collaboration-creator-account-id-1"),
				Status:                        "crm-status-1",
				CreateTime:                    &now,
			},
		},
	}
	mockSvc.On("ListMemberships", mock.Anything, secondPage).Return(page2, nil).Once()

	mockSvc.On("ListTagsForResource", mock.Anything, mock.Anything).Return(&cleanrooms.ListTagsForResourceOutput{
		Tags: map[string]string{tagKey: tagValue},
	}, nil)

	lister := CleanRoomsMembershipLister{mockSvc: mockSvc}

	resources, err := lister.List(context.TODO(), testListerOpts)
	a.NoError(err)
	a.Len(resources, 2)

	r := resources[0].(*CleanRoomsMembership)
	a.Equal("crm-id-0", aws.ToString(r.ID))
	a.Equal("crm-arn-0", aws.ToString(r.ARN))
	a.Equal("crm-collaboration-id-0", aws.ToString(r.CollaborationID))
	a.Equal("crm-collaboration-name-0", aws.ToString(r.CollaborationName))
	a.Equal("crm-collaboration-creator-account-id-0", aws.ToString(r.CollaborationCreatorAccountID))
	a.Equal("crm-status-0", r.Status)
	a.Equal(now, *r.CreatedAt)
	a.Equal(testListerOpts.AccountID, r.accountID)
	a.Equal(tagValue, r.Tags[tagKey])

	r = resources[1].(*CleanRoomsMembership)
	a.Equal("crm-id-1", aws.ToString(r.ID))
	a.Equal("crm-arn-1", aws.ToString(r.ARN))
	a.Equal("crm-collaboration-id-1", aws.ToString(r.CollaborationID))
	a.Equal("crm-collaboration-name-1", aws.ToString(r.CollaborationName))
	a.Equal("crm-collaboration-creator-account-id-1", aws.ToString(r.CollaborationCreatorAccountID))
	a.Equal("crm-status-1", r.Status)
	a.Equal(now, *r.CreatedAt)
	a.Equal(testListerOpts.AccountID, r.accountID)
	a.Equal(tagValue, r.Tags[tagKey])

	mockSvc.AssertExpectations(t)
}
