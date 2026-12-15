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

func Test_Mock_WellArchitectedLens_List(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockWellArchitectedClient)

	mockSvc.On("ListLenses", mock.Anything,
		mock.MatchedBy(func(in *wellarchitected.ListLensesInput) bool {
			return in.LensType == watypes.LensTypeCustomSelf && in.NextToken == nil
		})).
		Return(&wellarchitected.ListLensesOutput{
			LensSummaries: []watypes.LensSummary{
				{LensArn: ptr.String("arn:lens/one"), LensName: ptr.String("one"), LensType: watypes.LensTypeCustomSelf},
			},
			NextToken: ptr.String(mockNextPageToken),
		}, nil).Once()
	mockSvc.On("ListLenses", mock.Anything,
		mock.MatchedBy(func(in *wellarchitected.ListLensesInput) bool {
			return in.LensType == watypes.LensTypeCustomSelf && in.NextToken != nil && *in.NextToken == mockNextPageToken
		})).
		Return(&wellarchitected.ListLensesOutput{
			LensSummaries: []watypes.LensSummary{
				{LensArn: ptr.String("arn:lens/two"), LensName: ptr.String("two"), LensType: watypes.LensTypeCustomSelf},
			},
		}, nil).Once()

	lister := WellArchitectedLensLister{mockSvc: mockSvc}
	resources, err := lister.List(context.TODO(), testListerOpts)
	a.Nil(err)
	a.Len(resources, 2)
	a.Equal("one", resources[0].(*WellArchitectedLens).String())
	a.Equal("two", resources[1].(*WellArchitectedLens).String())
	mockSvc.AssertExpectations(t)
}

func Test_Mock_WellArchitectedLens_Remove(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockWellArchitectedClient)

	mockSvc.On("DeleteLens", mock.Anything, &wellarchitected.DeleteLensInput{
		LensAlias:  ptr.String("arn:lens/one"),
		LensStatus: watypes.LensStatusTypeAll,
	}).Return(&wellarchitected.DeleteLensOutput{}, nil)

	r := WellArchitectedLens{svc: mockSvc, ARN: ptr.String("arn:lens/one"), Alias: ptr.String("alias-one"),
		Name: ptr.String("one")}
	a.Nil(r.Remove(context.TODO()))
	mockSvc.AssertExpectations(t)
}

func Test_Mock_WellArchitectedLens_Properties(t *testing.T) {
	a := assert.New(t)
	now := time.Now().UTC()

	r := WellArchitectedLens{
		ARN:       ptr.String("arn:lens/one"),
		Alias:     ptr.String("arn:lens/one"),
		Name:      ptr.String("one"),
		Type:      "CUSTOM_SELF",
		Status:    "CURRENT",
		Version:   ptr.String("1.0"),
		Owner:     ptr.String("012345678901"),
		CreatedAt: &now,
	}

	props := r.Properties()
	a.Equal("arn:lens/one", props.Get("ARN"))
	a.Equal("one", props.Get("Name"))
	a.Equal("CUSTOM_SELF", props.Get("Type"))
	a.Equal("CURRENT", props.Get("Status"))
	a.Equal("1.0", props.Get("Version"))
	a.Equal("012345678901", props.Get("Owner"))
	a.Equal(now.Format(time.RFC3339), props.Get("CreatedAt"))
	a.Equal("one", r.String())
}
