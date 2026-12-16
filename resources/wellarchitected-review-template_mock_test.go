package resources

import (
	"context"
	"testing"
	"time"

	"github.com/gotidy/ptr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"github.com/aws/aws-sdk-go-v2/service/wellarchitected"
	watypes "github.com/aws/aws-sdk-go-v2/service/wellarchitected/types"
)

func Test_Mock_WellArchitectedReviewTemplate_List(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockWellArchitectedClient)

	mockSvc.On("ListReviewTemplates", mock.Anything,
		mock.MatchedBy(func(in *wellarchitected.ListReviewTemplatesInput) bool { return in.NextToken == nil })).
		Return(&wellarchitected.ListReviewTemplatesOutput{
			ReviewTemplates: []watypes.ReviewTemplateSummary{
				{TemplateArn: ptr.String("arn:template/one"), TemplateName: ptr.String("one"),
					Owner: ptr.String("012345678901")},
			},
			NextToken: ptr.String(mockNextPageToken),
		}, nil).Once()
	mockSvc.On("ListReviewTemplates", mock.Anything,
		mock.MatchedBy(func(in *wellarchitected.ListReviewTemplatesInput) bool {
			return in.NextToken != nil && *in.NextToken == mockNextPageToken
		})).
		Return(&wellarchitected.ListReviewTemplatesOutput{
			ReviewTemplates: []watypes.ReviewTemplateSummary{
				{TemplateArn: ptr.String("arn:template/shared"), TemplateName: ptr.String("shared"),
					Owner: ptr.String("999999999999")},
			},
		}, nil).Once()

	lister := WellArchitectedReviewTemplateLister{mockSvc: mockSvc}
	resources, err := lister.List(context.TODO(), testListerOpts)
	a.Nil(err)
	a.Len(resources, 2)
	a.Equal("one", resources[0].(*WellArchitectedReviewTemplate).String())
	a.Nil(resources[0].(*WellArchitectedReviewTemplate).Filter())
	a.NotNil(resources[1].(*WellArchitectedReviewTemplate).Filter())
	mockSvc.AssertExpectations(t)
}

func Test_Mock_WellArchitectedReviewTemplate_Remove(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockWellArchitectedClient)

	mockSvc.On("DeleteReviewTemplate", mock.Anything, &wellarchitected.DeleteReviewTemplateInput{
		TemplateArn: ptr.String("arn:template/one"),
	}).Return(&wellarchitected.DeleteReviewTemplateOutput{}, nil)

	r := WellArchitectedReviewTemplate{svc: mockSvc, ARN: ptr.String("arn:template/one"), Name: ptr.String("one")}
	a.Nil(r.Remove(context.TODO()))
	mockSvc.AssertExpectations(t)
}

func Test_Mock_WellArchitectedReviewTemplate_Properties(t *testing.T) {
	a := assert.New(t)
	now := time.Now().UTC()

	r := WellArchitectedReviewTemplate{
		ARN:          ptr.String("arn:template/one"),
		Name:         ptr.String("one"),
		Owner:        ptr.String("012345678901"),
		UpdateStatus: "CURRENT",
		UpdatedAt:    &now,
	}

	props := r.Properties()
	a.Equal("arn:template/one", props.Get("ARN"))
	a.Equal("one", props.Get("Name"))
	a.Equal("012345678901", props.Get("Owner"))
	a.Equal("CURRENT", props.Get("UpdateStatus"))
	a.Equal(now.Format(time.RFC3339), props.Get("UpdatedAt"))
	a.Equal("one", r.String())
}

func Test_Mock_WellArchitectedReviewTemplate_Filter(t *testing.T) {
	a := assert.New(t)
	account := ptr.String("012345678901")

	a.Nil((&WellArchitectedReviewTemplate{accountID: account, Owner: account}).Filter())
	a.NotNil((&WellArchitectedReviewTemplate{accountID: account, Owner: ptr.String("999999999999")}).Filter())
}
