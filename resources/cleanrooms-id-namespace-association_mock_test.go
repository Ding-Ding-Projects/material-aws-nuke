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

type mockCleanRoomsIDNamespaceAssociationClient struct {
	mock.Mock
}

func (m *mockCleanRoomsIDNamespaceAssociationClient) ListMemberships(ctx context.Context,
	params *cleanrooms.ListMembershipsInput, _ ...func(*cleanrooms.Options),
) (*cleanrooms.ListMembershipsOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*cleanrooms.ListMembershipsOutput), args.Error(1)
}

//nolint:staticcheck // the method name has to match the AWS SDK operation
func (m *mockCleanRoomsIDNamespaceAssociationClient) ListIdNamespaceAssociations(ctx context.Context,
	params *cleanrooms.ListIdNamespaceAssociationsInput, _ ...func(*cleanrooms.Options),
) (*cleanrooms.ListIdNamespaceAssociationsOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*cleanrooms.ListIdNamespaceAssociationsOutput), args.Error(1)
}

func (m *mockCleanRoomsIDNamespaceAssociationClient) ListTagsForResource(ctx context.Context,
	params *cleanrooms.ListTagsForResourceInput, _ ...func(*cleanrooms.Options),
) (*cleanrooms.ListTagsForResourceOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*cleanrooms.ListTagsForResourceOutput), args.Error(1)
}

//nolint:staticcheck // the method name has to match the AWS SDK operation
func (m *mockCleanRoomsIDNamespaceAssociationClient) DeleteIdNamespaceAssociation(ctx context.Context,
	params *cleanrooms.DeleteIdNamespaceAssociationInput, _ ...func(*cleanrooms.Options),
) (*cleanrooms.DeleteIdNamespaceAssociationOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*cleanrooms.DeleteIdNamespaceAssociationOutput), args.Error(1)
}

func Test_CleanRoomsIDNamespaceAssociation_Properties(t *testing.T) {
	a := assert.New(t)
	now := time.Now().UTC().Truncate(time.Second)

	r := &CleanRoomsIDNamespaceAssociation{
		ID:              ptr.String("crina-id"),
		ARN:             ptr.String("crina-arn"),
		Name:            ptr.String("crina-name"),
		MembershipID:    ptr.String("crina-membership-id"),
		CollaborationID: ptr.String("crina-collaboration-id"),
		CreatedAt:       &now,
		Tags:            map[string]string{"crina-tag": "crina-tag-value"},
	}

	props := r.Properties()

	a.Equal("crina-id", props.Get("ID"))
	a.Equal("crina-arn", props.Get("ARN"))
	a.Equal("crina-name", props.Get("Name"))
	a.Equal("crina-membership-id", props.Get("MembershipID"))
	a.Equal("crina-collaboration-id", props.Get("CollaborationID"))
	a.Equal(now.Format(time.RFC3339), props.Get("CreatedAt"))
	a.Equal("crina-tag-value", props.Get("tag:crina-tag"))
}

func Test_CleanRoomsIDNamespaceAssociation_String(t *testing.T) {
	a := assert.New(t)

	r := &CleanRoomsIDNamespaceAssociation{
		Name: ptr.String("crina-name-string"),
	}

	a.Equal("crina-name-string", r.String())
}

func Test_Mock_CleanRoomsIDNamespaceAssociation_Remove(t *testing.T) {
	a := assert.New(t)

	mockSvc := new(mockCleanRoomsIDNamespaceAssociationClient)

	r := &CleanRoomsIDNamespaceAssociation{
		svc:          mockSvc,
		ID:           ptr.String("crina-id-remove"),
		MembershipID: ptr.String("crina-membership-id-remove"),
	}

	mockSvc.On("DeleteIdNamespaceAssociation", mock.Anything, &cleanrooms.DeleteIdNamespaceAssociationInput{
		IdNamespaceAssociationIdentifier: ptr.String("crina-id-remove"),
		MembershipIdentifier:             ptr.String("crina-membership-id-remove"),
	}).Return(&cleanrooms.DeleteIdNamespaceAssociationOutput{}, nil).Once()

	err := r.Remove(context.TODO())
	a.NoError(err)
	mockSvc.AssertExpectations(t)
}

func Test_Mock_CleanRoomsIDNamespaceAssociation_List(t *testing.T) {
	a := assert.New(t)
	parentID := "crina-parent"
	tagKey := "crina-tag"
	tagValue := "crina-tag-value"
	now := time.Now().UTC().Truncate(time.Second)

	mockSvc := new(mockCleanRoomsIDNamespaceAssociationClient)

	mockSvc.On("ListMemberships", mock.Anything, mock.Anything).Return(&cleanrooms.ListMembershipsOutput{
		MembershipSummaries: []cleanroomstypes.MembershipSummary{
			{Id: ptr.String(parentID), Status: cleanroomstypes.MembershipStatusActive},
			{Id: ptr.String("crina-parent-removed"), Status: cleanroomstypes.MembershipStatusRemoved},
		},
	}, nil).Once()

	firstPage := mock.MatchedBy(func(in *cleanrooms.ListIdNamespaceAssociationsInput) bool {
		return in.NextToken == nil && aws.ToString(in.MembershipIdentifier) == parentID
	})
	secondPage := mock.MatchedBy(func(in *cleanrooms.ListIdNamespaceAssociationsInput) bool {
		return aws.ToString(in.NextToken) == "crina-page-2" && aws.ToString(in.MembershipIdentifier) == parentID
	})

	page1 := &cleanrooms.ListIdNamespaceAssociationsOutput{
		IdNamespaceAssociationSummaries: []cleanroomstypes.IdNamespaceAssociationSummary{
			{
				Id:              ptr.String("crina-id-0"),
				Arn:             ptr.String("crina-arn-0"),
				Name:            ptr.String("crina-name-0"),
				MembershipId:    ptr.String("crina-membership-id-0"),
				CollaborationId: ptr.String("crina-collaboration-id-0"),
				CreateTime:      &now,
			},
		},
		NextToken: ptr.String("crina-page-2"),
	}
	mockSvc.On("ListIdNamespaceAssociations", mock.Anything, firstPage).Return(page1, nil).Once()

	page2 := &cleanrooms.ListIdNamespaceAssociationsOutput{
		IdNamespaceAssociationSummaries: []cleanroomstypes.IdNamespaceAssociationSummary{
			{
				Id:              ptr.String("crina-id-1"),
				Arn:             ptr.String("crina-arn-1"),
				Name:            ptr.String("crina-name-1"),
				MembershipId:    ptr.String("crina-membership-id-1"),
				CollaborationId: ptr.String("crina-collaboration-id-1"),
				CreateTime:      &now,
			},
		},
	}
	mockSvc.On("ListIdNamespaceAssociations", mock.Anything, secondPage).Return(page2, nil).Once()

	mockSvc.On("ListTagsForResource", mock.Anything, mock.Anything).Return(&cleanrooms.ListTagsForResourceOutput{
		Tags: map[string]string{tagKey: tagValue},
	}, nil)

	lister := CleanRoomsIDNamespaceAssociationLister{mockSvc: mockSvc}

	resources, err := lister.List(context.TODO(), testListerOpts)
	a.NoError(err)
	a.Len(resources, 2)

	r := resources[0].(*CleanRoomsIDNamespaceAssociation)
	a.Equal("crina-id-0", aws.ToString(r.ID))
	a.Equal("crina-arn-0", aws.ToString(r.ARN))
	a.Equal("crina-name-0", aws.ToString(r.Name))
	a.Equal("crina-membership-id-0", aws.ToString(r.MembershipID))
	a.Equal("crina-collaboration-id-0", aws.ToString(r.CollaborationID))
	a.Equal(now, *r.CreatedAt)
	a.Equal(tagValue, r.Tags[tagKey])

	r = resources[1].(*CleanRoomsIDNamespaceAssociation)
	a.Equal("crina-id-1", aws.ToString(r.ID))
	a.Equal("crina-arn-1", aws.ToString(r.ARN))
	a.Equal("crina-name-1", aws.ToString(r.Name))
	a.Equal("crina-membership-id-1", aws.ToString(r.MembershipID))
	a.Equal("crina-collaboration-id-1", aws.ToString(r.CollaborationID))
	a.Equal(now, *r.CreatedAt)
	a.Equal(tagValue, r.Tags[tagKey])

	mockSvc.AssertExpectations(t)
}
