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

type mockCleanRoomsAnalysisTemplateClient struct {
	mock.Mock
}

func (m *mockCleanRoomsAnalysisTemplateClient) ListMemberships(ctx context.Context,
	params *cleanrooms.ListMembershipsInput, _ ...func(*cleanrooms.Options),
) (*cleanrooms.ListMembershipsOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*cleanrooms.ListMembershipsOutput), args.Error(1)
}

func (m *mockCleanRoomsAnalysisTemplateClient) ListAnalysisTemplates(ctx context.Context,
	params *cleanrooms.ListAnalysisTemplatesInput, _ ...func(*cleanrooms.Options),
) (*cleanrooms.ListAnalysisTemplatesOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*cleanrooms.ListAnalysisTemplatesOutput), args.Error(1)
}

func (m *mockCleanRoomsAnalysisTemplateClient) ListTagsForResource(ctx context.Context,
	params *cleanrooms.ListTagsForResourceInput, _ ...func(*cleanrooms.Options),
) (*cleanrooms.ListTagsForResourceOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*cleanrooms.ListTagsForResourceOutput), args.Error(1)
}

func (m *mockCleanRoomsAnalysisTemplateClient) DeleteAnalysisTemplate(ctx context.Context,
	params *cleanrooms.DeleteAnalysisTemplateInput, _ ...func(*cleanrooms.Options),
) (*cleanrooms.DeleteAnalysisTemplateOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*cleanrooms.DeleteAnalysisTemplateOutput), args.Error(1)
}

func Test_CleanRoomsAnalysisTemplate_Properties(t *testing.T) {
	a := assert.New(t)
	now := time.Now().UTC().Truncate(time.Second)

	r := &CleanRoomsAnalysisTemplate{
		ID:              ptr.String("crat-id"),
		ARN:             ptr.String("crat-arn"),
		Name:            ptr.String("crat-name"),
		MembershipID:    ptr.String("crat-membership-id"),
		CollaborationID: ptr.String("crat-collaboration-id"),
		CreatedAt:       &now,
		Tags:            map[string]string{"crat-tag": "crat-tag-value"},
	}

	props := r.Properties()

	a.Equal("crat-id", props.Get("ID"))
	a.Equal("crat-arn", props.Get("ARN"))
	a.Equal("crat-name", props.Get("Name"))
	a.Equal("crat-membership-id", props.Get("MembershipID"))
	a.Equal("crat-collaboration-id", props.Get("CollaborationID"))
	a.Equal(now.Format(time.RFC3339), props.Get("CreatedAt"))
	a.Equal("crat-tag-value", props.Get("tag:crat-tag"))
}

func Test_CleanRoomsAnalysisTemplate_String(t *testing.T) {
	a := assert.New(t)

	r := &CleanRoomsAnalysisTemplate{
		Name: ptr.String("crat-name-string"),
	}

	a.Equal("crat-name-string", r.String())
}

func Test_Mock_CleanRoomsAnalysisTemplate_Remove(t *testing.T) {
	a := assert.New(t)

	mockSvc := new(mockCleanRoomsAnalysisTemplateClient)

	r := &CleanRoomsAnalysisTemplate{
		svc:          mockSvc,
		ID:           ptr.String("crat-id-remove"),
		MembershipID: ptr.String("crat-membership-id-remove"),
	}

	mockSvc.On("DeleteAnalysisTemplate", mock.Anything, &cleanrooms.DeleteAnalysisTemplateInput{
		AnalysisTemplateIdentifier: ptr.String("crat-id-remove"),
		MembershipIdentifier:       ptr.String("crat-membership-id-remove"),
	}).Return(&cleanrooms.DeleteAnalysisTemplateOutput{}, nil).Once()

	err := r.Remove(context.TODO())
	a.NoError(err)
	mockSvc.AssertExpectations(t)
}

func Test_Mock_CleanRoomsAnalysisTemplate_List(t *testing.T) {
	a := assert.New(t)
	parentID := "crat-parent"
	tagKey := "crat-tag"
	tagValue := "crat-tag-value"
	now := time.Now().UTC().Truncate(time.Second)

	mockSvc := new(mockCleanRoomsAnalysisTemplateClient)

	mockSvc.On("ListMemberships", mock.Anything, mock.Anything).Return(&cleanrooms.ListMembershipsOutput{
		MembershipSummaries: []cleanroomstypes.MembershipSummary{
			{Id: ptr.String(parentID), Status: cleanroomstypes.MembershipStatusActive},
			{Id: ptr.String("crat-parent-removed"), Status: cleanroomstypes.MembershipStatusRemoved},
		},
	}, nil).Once()

	firstPage := mock.MatchedBy(func(in *cleanrooms.ListAnalysisTemplatesInput) bool {
		return in.NextToken == nil && aws.ToString(in.MembershipIdentifier) == parentID
	})
	secondPage := mock.MatchedBy(func(in *cleanrooms.ListAnalysisTemplatesInput) bool {
		return aws.ToString(in.NextToken) == "crat-page-2" && aws.ToString(in.MembershipIdentifier) == parentID
	})

	page1 := &cleanrooms.ListAnalysisTemplatesOutput{
		AnalysisTemplateSummaries: []cleanroomstypes.AnalysisTemplateSummary{
			{
				Id:              ptr.String("crat-id-0"),
				Arn:             ptr.String("crat-arn-0"),
				Name:            ptr.String("crat-name-0"),
				MembershipId:    ptr.String("crat-membership-id-0"),
				CollaborationId: ptr.String("crat-collaboration-id-0"),
				CreateTime:      &now,
			},
		},
		NextToken: ptr.String("crat-page-2"),
	}
	mockSvc.On("ListAnalysisTemplates", mock.Anything, firstPage).Return(page1, nil).Once()

	page2 := &cleanrooms.ListAnalysisTemplatesOutput{
		AnalysisTemplateSummaries: []cleanroomstypes.AnalysisTemplateSummary{
			{
				Id:              ptr.String("crat-id-1"),
				Arn:             ptr.String("crat-arn-1"),
				Name:            ptr.String("crat-name-1"),
				MembershipId:    ptr.String("crat-membership-id-1"),
				CollaborationId: ptr.String("crat-collaboration-id-1"),
				CreateTime:      &now,
			},
		},
	}
	mockSvc.On("ListAnalysisTemplates", mock.Anything, secondPage).Return(page2, nil).Once()

	mockSvc.On("ListTagsForResource", mock.Anything, mock.Anything).Return(&cleanrooms.ListTagsForResourceOutput{
		Tags: map[string]string{tagKey: tagValue},
	}, nil)

	lister := CleanRoomsAnalysisTemplateLister{mockSvc: mockSvc}

	resources, err := lister.List(context.TODO(), testListerOpts)
	a.NoError(err)
	a.Len(resources, 2)

	r := resources[0].(*CleanRoomsAnalysisTemplate)
	a.Equal("crat-id-0", aws.ToString(r.ID))
	a.Equal("crat-arn-0", aws.ToString(r.ARN))
	a.Equal("crat-name-0", aws.ToString(r.Name))
	a.Equal("crat-membership-id-0", aws.ToString(r.MembershipID))
	a.Equal("crat-collaboration-id-0", aws.ToString(r.CollaborationID))
	a.Equal(now, *r.CreatedAt)
	a.Equal(tagValue, r.Tags[tagKey])

	r = resources[1].(*CleanRoomsAnalysisTemplate)
	a.Equal("crat-id-1", aws.ToString(r.ID))
	a.Equal("crat-arn-1", aws.ToString(r.ARN))
	a.Equal("crat-name-1", aws.ToString(r.Name))
	a.Equal("crat-membership-id-1", aws.ToString(r.MembershipID))
	a.Equal("crat-collaboration-id-1", aws.ToString(r.CollaborationID))
	a.Equal(now, *r.CreatedAt)
	a.Equal(tagValue, r.Tags[tagKey])

	mockSvc.AssertExpectations(t)
}
