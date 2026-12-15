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

func Test_Mock_WellArchitectedProfile_List(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockWellArchitectedClient)

	mockSvc.On("ListProfiles", mock.Anything,
		mock.MatchedBy(func(in *wellarchitected.ListProfilesInput) bool {
			return in.ProfileOwnerType == watypes.ProfileOwnerTypeSelf && in.NextToken == nil
		})).
		Return(&wellarchitected.ListProfilesOutput{
			ProfileSummaries: []watypes.ProfileSummary{
				{ProfileArn: ptr.String("arn:profile/one"), ProfileName: ptr.String("one")},
			},
			NextToken: ptr.String(mockNextPageToken),
		}, nil).Once()
	mockSvc.On("ListProfiles", mock.Anything,
		mock.MatchedBy(func(in *wellarchitected.ListProfilesInput) bool {
			return in.ProfileOwnerType == watypes.ProfileOwnerTypeSelf && in.NextToken != nil && *in.NextToken == mockNextPageToken
		})).
		Return(&wellarchitected.ListProfilesOutput{
			ProfileSummaries: []watypes.ProfileSummary{
				{ProfileArn: ptr.String("arn:profile/two"), ProfileName: ptr.String("two")},
			},
		}, nil).Once()

	lister := WellArchitectedProfileLister{mockSvc: mockSvc}
	resources, err := lister.List(context.TODO(), testListerOpts)
	a.Nil(err)
	a.Len(resources, 2)
	a.Equal("one", resources[0].(*WellArchitectedProfile).String())
	a.Equal("two", resources[1].(*WellArchitectedProfile).String())
	mockSvc.AssertExpectations(t)
}

func Test_Mock_WellArchitectedProfile_Remove(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockWellArchitectedClient)

	mockSvc.On("DeleteProfile", mock.Anything, &wellarchitected.DeleteProfileInput{
		ProfileArn: ptr.String("arn:profile/one"),
	}).Return(&wellarchitected.DeleteProfileOutput{}, nil)

	r := WellArchitectedProfile{svc: mockSvc, ARN: ptr.String("arn:profile/one"), Name: ptr.String("one")}
	a.Nil(r.Remove(context.TODO()))
	mockSvc.AssertExpectations(t)
}

func Test_Mock_WellArchitectedProfile_Properties(t *testing.T) {
	a := assert.New(t)
	now := time.Now().UTC()

	r := WellArchitectedProfile{
		ARN:       ptr.String("arn:profile/one"),
		Name:      ptr.String("one"),
		Version:   ptr.String("1"),
		Owner:     ptr.String("012345678901"),
		CreatedAt: &now,
	}

	props := r.Properties()
	a.Equal("arn:profile/one", props.Get("ARN"))
	a.Equal("one", props.Get("Name"))
	a.Equal("1", props.Get("Version"))
	a.Equal("012345678901", props.Get("Owner"))
	a.Equal(now.Format(time.RFC3339), props.Get("CreatedAt"))
	a.Equal("one", r.String())
}
