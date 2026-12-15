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

type mockCleanRoomsConfiguredAudienceModelAssociationClient struct {
	mock.Mock
}

func (m *mockCleanRoomsConfiguredAudienceModelAssociationClient) ListMemberships(ctx context.Context,
	params *cleanrooms.ListMembershipsInput, _ ...func(*cleanrooms.Options),
) (*cleanrooms.ListMembershipsOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*cleanrooms.ListMembershipsOutput), args.Error(1)
}

func (m *mockCleanRoomsConfiguredAudienceModelAssociationClient) ListConfiguredAudienceModelAssociations(ctx context.Context,
	params *cleanrooms.ListConfiguredAudienceModelAssociationsInput, _ ...func(*cleanrooms.Options),
) (*cleanrooms.ListConfiguredAudienceModelAssociationsOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*cleanrooms.ListConfiguredAudienceModelAssociationsOutput), args.Error(1)
}

func (m *mockCleanRoomsConfiguredAudienceModelAssociationClient) ListTagsForResource(ctx context.Context,
	params *cleanrooms.ListTagsForResourceInput, _ ...func(*cleanrooms.Options),
) (*cleanrooms.ListTagsForResourceOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*cleanrooms.ListTagsForResourceOutput), args.Error(1)
}

func (m *mockCleanRoomsConfiguredAudienceModelAssociationClient) DeleteConfiguredAudienceModelAssociation(ctx context.Context,
	params *cleanrooms.DeleteConfiguredAudienceModelAssociationInput, _ ...func(*cleanrooms.Options),
) (*cleanrooms.DeleteConfiguredAudienceModelAssociationOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*cleanrooms.DeleteConfiguredAudienceModelAssociationOutput), args.Error(1)
}

func Test_CleanRoomsConfiguredAudienceModelAssociation_Properties(t *testing.T) {
	a := assert.New(t)
	now := time.Now().UTC().Truncate(time.Second)

	r := &CleanRoomsConfiguredAudienceModelAssociation{
		ID:                         ptr.String("crcama-id"),
		ARN:                        ptr.String("crcama-arn"),
		Name:                       ptr.String("crcama-name"),
		MembershipID:               ptr.String("crcama-membership-id"),
		CollaborationID:            ptr.String("crcama-collaboration-id"),
		ConfiguredAudienceModelARN: ptr.String("crcama-configured-audience-model-arn"),
		CreatedAt:                  &now,
		Tags:                       map[string]string{"crcama-tag": "crcama-tag-value"},
	}

	props := r.Properties()

	a.Equal("crcama-id", props.Get("ID"))
	a.Equal("crcama-arn", props.Get("ARN"))
	a.Equal("crcama-name", props.Get("Name"))
	a.Equal("crcama-membership-id", props.Get("MembershipID"))
	a.Equal("crcama-collaboration-id", props.Get("CollaborationID"))
	a.Equal("crcama-configured-audience-model-arn", props.Get("ConfiguredAudienceModelARN"))
	a.Equal(now.Format(time.RFC3339), props.Get("CreatedAt"))
	a.Equal("crcama-tag-value", props.Get("tag:crcama-tag"))
}

func Test_CleanRoomsConfiguredAudienceModelAssociation_String(t *testing.T) {
	a := assert.New(t)

	r := &CleanRoomsConfiguredAudienceModelAssociation{
		Name: ptr.String("crcama-name-string"),
	}

	a.Equal("crcama-name-string", r.String())
}

func Test_Mock_CleanRoomsConfiguredAudienceModelAssociation_Remove(t *testing.T) {
	a := assert.New(t)

	mockSvc := new(mockCleanRoomsConfiguredAudienceModelAssociationClient)

	r := &CleanRoomsConfiguredAudienceModelAssociation{
		svc:          mockSvc,
		ID:           ptr.String("crcama-id-remove"),
		MembershipID: ptr.String("crcama-membership-id-remove"),
	}

	mockSvc.On("DeleteConfiguredAudienceModelAssociation", mock.Anything, &cleanrooms.DeleteConfiguredAudienceModelAssociationInput{
		ConfiguredAudienceModelAssociationIdentifier: ptr.String("crcama-id-remove"),
		MembershipIdentifier:                         ptr.String("crcama-membership-id-remove"),
	}).Return(&cleanrooms.DeleteConfiguredAudienceModelAssociationOutput{}, nil).Once()

	err := r.Remove(context.TODO())
	a.NoError(err)
	mockSvc.AssertExpectations(t)
}

func Test_Mock_CleanRoomsConfiguredAudienceModelAssociation_List(t *testing.T) {
	a := assert.New(t)
	parentID := "crcama-parent"
	tagKey := "crcama-tag"
	tagValue := "crcama-tag-value"
	now := time.Now().UTC().Truncate(time.Second)

	mockSvc := new(mockCleanRoomsConfiguredAudienceModelAssociationClient)

	mockSvc.On("ListMemberships", mock.Anything, mock.Anything).Return(&cleanrooms.ListMembershipsOutput{
		MembershipSummaries: []cleanroomstypes.MembershipSummary{
			{Id: ptr.String(parentID), Status: cleanroomstypes.MembershipStatusActive},
			{Id: ptr.String("crcama-parent-removed"), Status: cleanroomstypes.MembershipStatusRemoved},
		},
	}, nil).Once()

	firstPage := mock.MatchedBy(func(in *cleanrooms.ListConfiguredAudienceModelAssociationsInput) bool {
		return in.NextToken == nil && aws.ToString(in.MembershipIdentifier) == parentID
	})
	secondPage := mock.MatchedBy(func(in *cleanrooms.ListConfiguredAudienceModelAssociationsInput) bool {
		return aws.ToString(in.NextToken) == "crcama-page-2" && aws.ToString(in.MembershipIdentifier) == parentID
	})

	page1 := &cleanrooms.ListConfiguredAudienceModelAssociationsOutput{
		ConfiguredAudienceModelAssociationSummaries: []cleanroomstypes.ConfiguredAudienceModelAssociationSummary{
			{
				Id:                         ptr.String("crcama-id-0"),
				Arn:                        ptr.String("crcama-arn-0"),
				Name:                       ptr.String("crcama-name-0"),
				MembershipId:               ptr.String("crcama-membership-id-0"),
				CollaborationId:            ptr.String("crcama-collaboration-id-0"),
				ConfiguredAudienceModelArn: ptr.String("crcama-configured-audience-model-arn-0"),
				CreateTime:                 &now,
			},
		},
		NextToken: ptr.String("crcama-page-2"),
	}
	mockSvc.On("ListConfiguredAudienceModelAssociations", mock.Anything, firstPage).Return(page1, nil).Once()

	page2 := &cleanrooms.ListConfiguredAudienceModelAssociationsOutput{
		ConfiguredAudienceModelAssociationSummaries: []cleanroomstypes.ConfiguredAudienceModelAssociationSummary{
			{
				Id:                         ptr.String("crcama-id-1"),
				Arn:                        ptr.String("crcama-arn-1"),
				Name:                       ptr.String("crcama-name-1"),
				MembershipId:               ptr.String("crcama-membership-id-1"),
				CollaborationId:            ptr.String("crcama-collaboration-id-1"),
				ConfiguredAudienceModelArn: ptr.String("crcama-configured-audience-model-arn-1"),
				CreateTime:                 &now,
			},
		},
	}
	mockSvc.On("ListConfiguredAudienceModelAssociations", mock.Anything, secondPage).Return(page2, nil).Once()

	mockSvc.On("ListTagsForResource", mock.Anything, mock.Anything).Return(&cleanrooms.ListTagsForResourceOutput{
		Tags: map[string]string{tagKey: tagValue},
	}, nil)

	lister := CleanRoomsConfiguredAudienceModelAssociationLister{mockSvc: mockSvc}

	resources, err := lister.List(context.TODO(), testListerOpts)
	a.NoError(err)
	a.Len(resources, 2)

	r := resources[0].(*CleanRoomsConfiguredAudienceModelAssociation)
	a.Equal("crcama-id-0", aws.ToString(r.ID))
	a.Equal("crcama-arn-0", aws.ToString(r.ARN))
	a.Equal("crcama-name-0", aws.ToString(r.Name))
	a.Equal("crcama-membership-id-0", aws.ToString(r.MembershipID))
	a.Equal("crcama-collaboration-id-0", aws.ToString(r.CollaborationID))
	a.Equal("crcama-configured-audience-model-arn-0", aws.ToString(r.ConfiguredAudienceModelARN))
	a.Equal(now, *r.CreatedAt)
	a.Equal(tagValue, r.Tags[tagKey])

	r = resources[1].(*CleanRoomsConfiguredAudienceModelAssociation)
	a.Equal("crcama-id-1", aws.ToString(r.ID))
	a.Equal("crcama-arn-1", aws.ToString(r.ARN))
	a.Equal("crcama-name-1", aws.ToString(r.Name))
	a.Equal("crcama-membership-id-1", aws.ToString(r.MembershipID))
	a.Equal("crcama-collaboration-id-1", aws.ToString(r.CollaborationID))
	a.Equal("crcama-configured-audience-model-arn-1", aws.ToString(r.ConfiguredAudienceModelARN))
	a.Equal(now, *r.CreatedAt)
	a.Equal(tagValue, r.Tags[tagKey])

	mockSvc.AssertExpectations(t)
}
