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

type mockCleanRoomsConfiguredTableAssociationClient struct {
	mock.Mock
}

func (m *mockCleanRoomsConfiguredTableAssociationClient) ListMemberships(ctx context.Context,
	params *cleanrooms.ListMembershipsInput, _ ...func(*cleanrooms.Options),
) (*cleanrooms.ListMembershipsOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*cleanrooms.ListMembershipsOutput), args.Error(1)
}

func (m *mockCleanRoomsConfiguredTableAssociationClient) ListConfiguredTableAssociations(ctx context.Context,
	params *cleanrooms.ListConfiguredTableAssociationsInput, _ ...func(*cleanrooms.Options),
) (*cleanrooms.ListConfiguredTableAssociationsOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*cleanrooms.ListConfiguredTableAssociationsOutput), args.Error(1)
}

func (m *mockCleanRoomsConfiguredTableAssociationClient) ListTagsForResource(ctx context.Context,
	params *cleanrooms.ListTagsForResourceInput, _ ...func(*cleanrooms.Options),
) (*cleanrooms.ListTagsForResourceOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*cleanrooms.ListTagsForResourceOutput), args.Error(1)
}

func (m *mockCleanRoomsConfiguredTableAssociationClient) DeleteConfiguredTableAssociation(ctx context.Context,
	params *cleanrooms.DeleteConfiguredTableAssociationInput, _ ...func(*cleanrooms.Options),
) (*cleanrooms.DeleteConfiguredTableAssociationOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*cleanrooms.DeleteConfiguredTableAssociationOutput), args.Error(1)
}

func Test_CleanRoomsConfiguredTableAssociation_Properties(t *testing.T) {
	a := assert.New(t)
	now := time.Now().UTC().Truncate(time.Second)

	r := &CleanRoomsConfiguredTableAssociation{
		ID:                ptr.String("crcta-id"),
		ARN:               ptr.String("crcta-arn"),
		Name:              ptr.String("crcta-name"),
		MembershipID:      ptr.String("crcta-membership-id"),
		ConfiguredTableID: ptr.String("crcta-configured-table-id"),
		CreatedAt:         &now,
		Tags:              map[string]string{"crcta-tag": "crcta-tag-value"},
	}

	props := r.Properties()

	a.Equal("crcta-id", props.Get("ID"))
	a.Equal("crcta-arn", props.Get("ARN"))
	a.Equal("crcta-name", props.Get("Name"))
	a.Equal("crcta-membership-id", props.Get("MembershipID"))
	a.Equal("crcta-configured-table-id", props.Get("ConfiguredTableID"))
	a.Equal(now.Format(time.RFC3339), props.Get("CreatedAt"))
	a.Equal("crcta-tag-value", props.Get("tag:crcta-tag"))
}

func Test_CleanRoomsConfiguredTableAssociation_String(t *testing.T) {
	a := assert.New(t)

	r := &CleanRoomsConfiguredTableAssociation{
		Name: ptr.String("crcta-name-string"),
	}

	a.Equal("crcta-name-string", r.String())
}

func Test_Mock_CleanRoomsConfiguredTableAssociation_Remove(t *testing.T) {
	a := assert.New(t)

	mockSvc := new(mockCleanRoomsConfiguredTableAssociationClient)

	r := &CleanRoomsConfiguredTableAssociation{
		svc:          mockSvc,
		ID:           ptr.String("crcta-id-remove"),
		MembershipID: ptr.String("crcta-membership-id-remove"),
	}

	mockSvc.On("DeleteConfiguredTableAssociation", mock.Anything, &cleanrooms.DeleteConfiguredTableAssociationInput{
		ConfiguredTableAssociationIdentifier: ptr.String("crcta-id-remove"),
		MembershipIdentifier:                 ptr.String("crcta-membership-id-remove"),
	}).Return(&cleanrooms.DeleteConfiguredTableAssociationOutput{}, nil).Once()

	err := r.Remove(context.TODO())
	a.NoError(err)
	mockSvc.AssertExpectations(t)
}

func Test_Mock_CleanRoomsConfiguredTableAssociation_List(t *testing.T) {
	a := assert.New(t)
	parentID := "crcta-parent"
	tagKey := "crcta-tag"
	tagValue := "crcta-tag-value"
	now := time.Now().UTC().Truncate(time.Second)

	mockSvc := new(mockCleanRoomsConfiguredTableAssociationClient)

	mockSvc.On("ListMemberships", mock.Anything, mock.Anything).Return(&cleanrooms.ListMembershipsOutput{
		MembershipSummaries: []cleanroomstypes.MembershipSummary{
			{Id: ptr.String(parentID), Status: cleanroomstypes.MembershipStatusActive},
			{Id: ptr.String("crcta-parent-removed"), Status: cleanroomstypes.MembershipStatusRemoved},
		},
	}, nil).Once()

	firstPage := mock.MatchedBy(func(in *cleanrooms.ListConfiguredTableAssociationsInput) bool {
		return in.NextToken == nil && aws.ToString(in.MembershipIdentifier) == parentID
	})
	secondPage := mock.MatchedBy(func(in *cleanrooms.ListConfiguredTableAssociationsInput) bool {
		return aws.ToString(in.NextToken) == "crcta-page-2" && aws.ToString(in.MembershipIdentifier) == parentID
	})

	page1 := &cleanrooms.ListConfiguredTableAssociationsOutput{
		ConfiguredTableAssociationSummaries: []cleanroomstypes.ConfiguredTableAssociationSummary{
			{
				Id:                ptr.String("crcta-id-0"),
				Arn:               ptr.String("crcta-arn-0"),
				Name:              ptr.String("crcta-name-0"),
				MembershipId:      ptr.String("crcta-membership-id-0"),
				ConfiguredTableId: ptr.String("crcta-configured-table-id-0"),
				CreateTime:        &now,
			},
		},
		NextToken: ptr.String("crcta-page-2"),
	}
	mockSvc.On("ListConfiguredTableAssociations", mock.Anything, firstPage).Return(page1, nil).Once()

	page2 := &cleanrooms.ListConfiguredTableAssociationsOutput{
		ConfiguredTableAssociationSummaries: []cleanroomstypes.ConfiguredTableAssociationSummary{
			{
				Id:                ptr.String("crcta-id-1"),
				Arn:               ptr.String("crcta-arn-1"),
				Name:              ptr.String("crcta-name-1"),
				MembershipId:      ptr.String("crcta-membership-id-1"),
				ConfiguredTableId: ptr.String("crcta-configured-table-id-1"),
				CreateTime:        &now,
			},
		},
	}
	mockSvc.On("ListConfiguredTableAssociations", mock.Anything, secondPage).Return(page2, nil).Once()

	mockSvc.On("ListTagsForResource", mock.Anything, mock.Anything).Return(&cleanrooms.ListTagsForResourceOutput{
		Tags: map[string]string{tagKey: tagValue},
	}, nil)

	lister := CleanRoomsConfiguredTableAssociationLister{mockSvc: mockSvc}

	resources, err := lister.List(context.TODO(), testListerOpts)
	a.NoError(err)
	a.Len(resources, 2)

	r := resources[0].(*CleanRoomsConfiguredTableAssociation)
	a.Equal("crcta-id-0", aws.ToString(r.ID))
	a.Equal("crcta-arn-0", aws.ToString(r.ARN))
	a.Equal("crcta-name-0", aws.ToString(r.Name))
	a.Equal("crcta-membership-id-0", aws.ToString(r.MembershipID))
	a.Equal("crcta-configured-table-id-0", aws.ToString(r.ConfiguredTableID))
	a.Equal(now, *r.CreatedAt)
	a.Equal(tagValue, r.Tags[tagKey])

	r = resources[1].(*CleanRoomsConfiguredTableAssociation)
	a.Equal("crcta-id-1", aws.ToString(r.ID))
	a.Equal("crcta-arn-1", aws.ToString(r.ARN))
	a.Equal("crcta-name-1", aws.ToString(r.Name))
	a.Equal("crcta-membership-id-1", aws.ToString(r.MembershipID))
	a.Equal("crcta-configured-table-id-1", aws.ToString(r.ConfiguredTableID))
	a.Equal(now, *r.CreatedAt)
	a.Equal(tagValue, r.Tags[tagKey])

	mockSvc.AssertExpectations(t)
}
