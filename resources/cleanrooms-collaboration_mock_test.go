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

type mockCleanRoomsCollaborationClient struct {
	mock.Mock
}

func (m *mockCleanRoomsCollaborationClient) ListCollaborations(ctx context.Context,
	params *cleanrooms.ListCollaborationsInput, _ ...func(*cleanrooms.Options),
) (*cleanrooms.ListCollaborationsOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*cleanrooms.ListCollaborationsOutput), args.Error(1)
}

func (m *mockCleanRoomsCollaborationClient) DeleteCollaboration(ctx context.Context,
	params *cleanrooms.DeleteCollaborationInput, _ ...func(*cleanrooms.Options),
) (*cleanrooms.DeleteCollaborationOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*cleanrooms.DeleteCollaborationOutput), args.Error(1)
}

func Test_CleanRoomsCollaboration_Properties(t *testing.T) {
	a := assert.New(t)
	now := time.Now().UTC().Truncate(time.Second)

	r := &CleanRoomsCollaboration{
		ID:               ptr.String("crc-id"),
		ARN:              ptr.String("crc-arn"),
		Name:             ptr.String("crc-name"),
		CreatorAccountID: ptr.String("crc-creator-account-id"),
		MemberStatus:     "crc-member-status",
		CreatedAt:        &now,
		accountID:        ptr.String("crc-account-id"),
	}

	props := r.Properties()

	a.Equal("crc-id", props.Get("ID"))
	a.Equal("crc-arn", props.Get("ARN"))
	a.Equal("crc-name", props.Get("Name"))
	a.Equal("crc-creator-account-id", props.Get("CreatorAccountID"))
	a.Equal("crc-member-status", props.Get("MemberStatus"))
	a.Equal(now.Format(time.RFC3339), props.Get("CreatedAt"))
}

func Test_CleanRoomsCollaboration_String(t *testing.T) {
	a := assert.New(t)

	r := &CleanRoomsCollaboration{
		Name: ptr.String("crc-name-string"),
	}

	a.Equal("crc-name-string", r.String())
}

func Test_CleanRoomsCollaboration_Filter_NotFiltered(t *testing.T) {
	a := assert.New(t)

	r := &CleanRoomsCollaboration{
		CreatorAccountID: testListerOpts.AccountID,
		accountID:        testListerOpts.AccountID,
	}

	err := r.Filter()
	a.NoError(err)
}

func Test_CleanRoomsCollaboration_Filter_Filtered1(t *testing.T) {
	a := assert.New(t)

	r := &CleanRoomsCollaboration{
		CreatorAccountID: ptr.String("333333333333"),
		accountID:        testListerOpts.AccountID,
	}

	err := r.Filter()
	a.Error(err)
	a.Contains(err.Error(), "only the account that created the collaboration")
}

func Test_Mock_CleanRoomsCollaboration_Remove(t *testing.T) {
	a := assert.New(t)

	mockSvc := new(mockCleanRoomsCollaborationClient)

	r := &CleanRoomsCollaboration{
		svc: mockSvc,
		ID:  ptr.String("crc-id-remove"),
	}

	mockSvc.On("DeleteCollaboration", mock.Anything, &cleanrooms.DeleteCollaborationInput{
		CollaborationIdentifier: ptr.String("crc-id-remove"),
	}).Return(&cleanrooms.DeleteCollaborationOutput{}, nil).Once()

	err := r.Remove(context.TODO())
	a.NoError(err)
	mockSvc.AssertExpectations(t)
}

func Test_Mock_CleanRoomsCollaboration_List(t *testing.T) {
	a := assert.New(t)
	now := time.Now().UTC().Truncate(time.Second)

	mockSvc := new(mockCleanRoomsCollaborationClient)

	firstPage := mock.MatchedBy(func(in *cleanrooms.ListCollaborationsInput) bool {
		return in.NextToken == nil
	})
	secondPage := mock.MatchedBy(func(in *cleanrooms.ListCollaborationsInput) bool {
		return aws.ToString(in.NextToken) == "crc-page-2"
	})

	page1 := &cleanrooms.ListCollaborationsOutput{
		CollaborationList: []cleanroomstypes.CollaborationSummary{
			{
				Id:               ptr.String("crc-id-0"),
				Arn:              ptr.String("crc-arn-0"),
				Name:             ptr.String("crc-name-0"),
				CreatorAccountId: ptr.String("crc-creator-account-id-0"),
				MemberStatus:     "crc-member-status-0",
				CreateTime:       &now,
			},
		},
		NextToken: ptr.String("crc-page-2"),
	}
	mockSvc.On("ListCollaborations", mock.Anything, firstPage).Return(page1, nil).Once()

	page2 := &cleanrooms.ListCollaborationsOutput{
		CollaborationList: []cleanroomstypes.CollaborationSummary{
			{
				Id:               ptr.String("crc-id-1"),
				Arn:              ptr.String("crc-arn-1"),
				Name:             ptr.String("crc-name-1"),
				CreatorAccountId: ptr.String("crc-creator-account-id-1"),
				MemberStatus:     "crc-member-status-1",
				CreateTime:       &now,
			},
		},
	}
	mockSvc.On("ListCollaborations", mock.Anything, secondPage).Return(page2, nil).Once()

	lister := CleanRoomsCollaborationLister{mockSvc: mockSvc}

	resources, err := lister.List(context.TODO(), testListerOpts)
	a.NoError(err)
	a.Len(resources, 2)

	r := resources[0].(*CleanRoomsCollaboration)
	a.Equal("crc-id-0", aws.ToString(r.ID))
	a.Equal("crc-arn-0", aws.ToString(r.ARN))
	a.Equal("crc-name-0", aws.ToString(r.Name))
	a.Equal("crc-creator-account-id-0", aws.ToString(r.CreatorAccountID))
	a.Equal("crc-member-status-0", r.MemberStatus)
	a.Equal(now, *r.CreatedAt)
	a.Equal(testListerOpts.AccountID, r.accountID)

	r = resources[1].(*CleanRoomsCollaboration)
	a.Equal("crc-id-1", aws.ToString(r.ID))
	a.Equal("crc-arn-1", aws.ToString(r.ARN))
	a.Equal("crc-name-1", aws.ToString(r.Name))
	a.Equal("crc-creator-account-id-1", aws.ToString(r.CreatorAccountID))
	a.Equal("crc-member-status-1", r.MemberStatus)
	a.Equal(now, *r.CreatedAt)
	a.Equal(testListerOpts.AccountID, r.accountID)

	mockSvc.AssertExpectations(t)
}
