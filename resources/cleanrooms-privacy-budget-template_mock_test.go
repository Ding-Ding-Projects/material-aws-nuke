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

type mockCleanRoomsPrivacyBudgetTemplateClient struct {
	mock.Mock
}

func (m *mockCleanRoomsPrivacyBudgetTemplateClient) ListMemberships(ctx context.Context,
	params *cleanrooms.ListMembershipsInput, _ ...func(*cleanrooms.Options),
) (*cleanrooms.ListMembershipsOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*cleanrooms.ListMembershipsOutput), args.Error(1)
}

func (m *mockCleanRoomsPrivacyBudgetTemplateClient) ListPrivacyBudgetTemplates(ctx context.Context,
	params *cleanrooms.ListPrivacyBudgetTemplatesInput, _ ...func(*cleanrooms.Options),
) (*cleanrooms.ListPrivacyBudgetTemplatesOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*cleanrooms.ListPrivacyBudgetTemplatesOutput), args.Error(1)
}

func (m *mockCleanRoomsPrivacyBudgetTemplateClient) ListTagsForResource(ctx context.Context,
	params *cleanrooms.ListTagsForResourceInput, _ ...func(*cleanrooms.Options),
) (*cleanrooms.ListTagsForResourceOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*cleanrooms.ListTagsForResourceOutput), args.Error(1)
}

func (m *mockCleanRoomsPrivacyBudgetTemplateClient) DeletePrivacyBudgetTemplate(ctx context.Context,
	params *cleanrooms.DeletePrivacyBudgetTemplateInput, _ ...func(*cleanrooms.Options),
) (*cleanrooms.DeletePrivacyBudgetTemplateOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*cleanrooms.DeletePrivacyBudgetTemplateOutput), args.Error(1)
}

func Test_CleanRoomsPrivacyBudgetTemplate_Properties(t *testing.T) {
	a := assert.New(t)
	now := time.Now().UTC().Truncate(time.Second)

	r := &CleanRoomsPrivacyBudgetTemplate{
		ID:                ptr.String("crpbt-id"),
		ARN:               ptr.String("crpbt-arn"),
		MembershipID:      ptr.String("crpbt-membership-id"),
		CollaborationID:   ptr.String("crpbt-collaboration-id"),
		PrivacyBudgetType: "crpbt-privacy-budget-type",
		CreatedAt:         &now,
		Tags:              map[string]string{"crpbt-tag": "crpbt-tag-value"},
	}

	props := r.Properties()

	a.Equal("crpbt-id", props.Get("ID"))
	a.Equal("crpbt-arn", props.Get("ARN"))
	a.Equal("crpbt-membership-id", props.Get("MembershipID"))
	a.Equal("crpbt-collaboration-id", props.Get("CollaborationID"))
	a.Equal("crpbt-privacy-budget-type", props.Get("PrivacyBudgetType"))
	a.Equal(now.Format(time.RFC3339), props.Get("CreatedAt"))
	a.Equal("crpbt-tag-value", props.Get("tag:crpbt-tag"))
}

func Test_CleanRoomsPrivacyBudgetTemplate_String(t *testing.T) {
	a := assert.New(t)

	r := &CleanRoomsPrivacyBudgetTemplate{
		ID: ptr.String("crpbt-id-string"),
	}

	a.Equal("crpbt-id-string", r.String())
}

func Test_Mock_CleanRoomsPrivacyBudgetTemplate_Remove(t *testing.T) {
	a := assert.New(t)

	mockSvc := new(mockCleanRoomsPrivacyBudgetTemplateClient)

	r := &CleanRoomsPrivacyBudgetTemplate{
		svc:          mockSvc,
		ID:           ptr.String("crpbt-id-remove"),
		MembershipID: ptr.String("crpbt-membership-id-remove"),
	}

	mockSvc.On("DeletePrivacyBudgetTemplate", mock.Anything, &cleanrooms.DeletePrivacyBudgetTemplateInput{
		PrivacyBudgetTemplateIdentifier: ptr.String("crpbt-id-remove"),
		MembershipIdentifier:            ptr.String("crpbt-membership-id-remove"),
	}).Return(&cleanrooms.DeletePrivacyBudgetTemplateOutput{}, nil).Once()

	err := r.Remove(context.TODO())
	a.NoError(err)
	mockSvc.AssertExpectations(t)
}

func Test_Mock_CleanRoomsPrivacyBudgetTemplate_List(t *testing.T) {
	a := assert.New(t)
	parentID := "crpbt-parent"
	tagKey := "crpbt-tag"
	tagValue := "crpbt-tag-value"
	now := time.Now().UTC().Truncate(time.Second)

	mockSvc := new(mockCleanRoomsPrivacyBudgetTemplateClient)

	mockSvc.On("ListMemberships", mock.Anything, mock.Anything).Return(&cleanrooms.ListMembershipsOutput{
		MembershipSummaries: []cleanroomstypes.MembershipSummary{
			{Id: ptr.String(parentID), Status: cleanroomstypes.MembershipStatusActive},
			{Id: ptr.String("crpbt-parent-removed"), Status: cleanroomstypes.MembershipStatusRemoved},
		},
	}, nil).Once()

	firstPage := mock.MatchedBy(func(in *cleanrooms.ListPrivacyBudgetTemplatesInput) bool {
		return in.NextToken == nil && aws.ToString(in.MembershipIdentifier) == parentID
	})
	secondPage := mock.MatchedBy(func(in *cleanrooms.ListPrivacyBudgetTemplatesInput) bool {
		return aws.ToString(in.NextToken) == "crpbt-page-2" && aws.ToString(in.MembershipIdentifier) == parentID
	})

	page1 := &cleanrooms.ListPrivacyBudgetTemplatesOutput{
		PrivacyBudgetTemplateSummaries: []cleanroomstypes.PrivacyBudgetTemplateSummary{
			{
				Id:                ptr.String("crpbt-id-0"),
				Arn:               ptr.String("crpbt-arn-0"),
				MembershipId:      ptr.String("crpbt-membership-id-0"),
				CollaborationId:   ptr.String("crpbt-collaboration-id-0"),
				PrivacyBudgetType: "crpbt-privacy-budget-type-0",
				CreateTime:        &now,
			},
		},
		NextToken: ptr.String("crpbt-page-2"),
	}
	mockSvc.On("ListPrivacyBudgetTemplates", mock.Anything, firstPage).Return(page1, nil).Once()

	page2 := &cleanrooms.ListPrivacyBudgetTemplatesOutput{
		PrivacyBudgetTemplateSummaries: []cleanroomstypes.PrivacyBudgetTemplateSummary{
			{
				Id:                ptr.String("crpbt-id-1"),
				Arn:               ptr.String("crpbt-arn-1"),
				MembershipId:      ptr.String("crpbt-membership-id-1"),
				CollaborationId:   ptr.String("crpbt-collaboration-id-1"),
				PrivacyBudgetType: "crpbt-privacy-budget-type-1",
				CreateTime:        &now,
			},
		},
	}
	mockSvc.On("ListPrivacyBudgetTemplates", mock.Anything, secondPage).Return(page2, nil).Once()

	mockSvc.On("ListTagsForResource", mock.Anything, mock.Anything).Return(&cleanrooms.ListTagsForResourceOutput{
		Tags: map[string]string{tagKey: tagValue},
	}, nil)

	lister := CleanRoomsPrivacyBudgetTemplateLister{mockSvc: mockSvc}

	resources, err := lister.List(context.TODO(), testListerOpts)
	a.NoError(err)
	a.Len(resources, 2)

	r := resources[0].(*CleanRoomsPrivacyBudgetTemplate)
	a.Equal("crpbt-id-0", aws.ToString(r.ID))
	a.Equal("crpbt-arn-0", aws.ToString(r.ARN))
	a.Equal("crpbt-membership-id-0", aws.ToString(r.MembershipID))
	a.Equal("crpbt-collaboration-id-0", aws.ToString(r.CollaborationID))
	a.Equal("crpbt-privacy-budget-type-0", r.PrivacyBudgetType)
	a.Equal(now, *r.CreatedAt)
	a.Equal(tagValue, r.Tags[tagKey])

	r = resources[1].(*CleanRoomsPrivacyBudgetTemplate)
	a.Equal("crpbt-id-1", aws.ToString(r.ID))
	a.Equal("crpbt-arn-1", aws.ToString(r.ARN))
	a.Equal("crpbt-membership-id-1", aws.ToString(r.MembershipID))
	a.Equal("crpbt-collaboration-id-1", aws.ToString(r.CollaborationID))
	a.Equal("crpbt-privacy-budget-type-1", r.PrivacyBudgetType)
	a.Equal(now, *r.CreatedAt)
	a.Equal(tagValue, r.Tags[tagKey])

	mockSvc.AssertExpectations(t)
}
