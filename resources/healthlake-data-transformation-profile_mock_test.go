package resources

import (
	"context"
	"testing"
	"time"

	"github.com/gotidy/ptr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/healthlake"
	healthlaketypes "github.com/aws/aws-sdk-go-v2/service/healthlake/types"
)

type mockHealthLakeDataTransformationProfileClient struct {
	mock.Mock
}

func (m *mockHealthLakeDataTransformationProfileClient) ListDataTransformationProfiles(ctx context.Context,
	params *healthlake.ListDataTransformationProfilesInput, _ ...func(*healthlake.Options),
) (*healthlake.ListDataTransformationProfilesOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*healthlake.ListDataTransformationProfilesOutput), args.Error(1)
}

func (m *mockHealthLakeDataTransformationProfileClient) DeleteDataTransformationProfile(ctx context.Context,
	params *healthlake.DeleteDataTransformationProfileInput, _ ...func(*healthlake.Options),
) (*healthlake.DeleteDataTransformationProfileOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*healthlake.DeleteDataTransformationProfileOutput), args.Error(1)
}

func Test_HealthLakeDataTransformationProfile_Properties(t *testing.T) {
	a := assert.New(t)
	now := time.Now().UTC().Truncate(time.Second)

	r := &HealthLakeDataTransformationProfile{
		ID:            ptr.String("hldtp-id"),
		Name:          ptr.String("hldtp-name"),
		SourceFormat:  "hldtp-source-format",
		TargetFormat:  "hldtp-target-format",
		LastUpdatedAt: &now,
	}

	props := r.Properties()

	a.Equal("hldtp-id", props.Get("ID"))
	a.Equal("hldtp-name", props.Get("Name"))
	a.Equal("hldtp-source-format", props.Get("SourceFormat"))
	a.Equal("hldtp-target-format", props.Get("TargetFormat"))
	a.Equal(now.Format(time.RFC3339), props.Get("LastUpdatedAt"))
}

func Test_HealthLakeDataTransformationProfile_String(t *testing.T) {
	a := assert.New(t)

	r := &HealthLakeDataTransformationProfile{
		Name: ptr.String("hldtp-name-string"),
	}

	a.Equal("hldtp-name-string", r.String())
}

func Test_Mock_HealthLakeDataTransformationProfile_Remove(t *testing.T) {
	a := assert.New(t)

	mockSvc := new(mockHealthLakeDataTransformationProfileClient)

	r := &HealthLakeDataTransformationProfile{
		svc: mockSvc,
		ID:  ptr.String("hldtp-id-remove"),
	}

	mockSvc.On("DeleteDataTransformationProfile", mock.Anything, &healthlake.DeleteDataTransformationProfileInput{
		ProfileId: ptr.String("hldtp-id-remove"),
	}).Return(&healthlake.DeleteDataTransformationProfileOutput{}, nil).Once()

	err := r.Remove(context.TODO())
	a.NoError(err)
	mockSvc.AssertExpectations(t)
}

func Test_Mock_HealthLakeDataTransformationProfile_List(t *testing.T) {
	a := assert.New(t)
	now := time.Now().UTC().Truncate(time.Second)

	mockSvc := new(mockHealthLakeDataTransformationProfileClient)

	// Formats other than CCDA return no profiles.
	mockSvc.On("ListDataTransformationProfiles", mock.Anything, mock.MatchedBy(func(in *healthlake.ListDataTransformationProfilesInput) bool {
		return in.SourceFormat != healthlaketypes.SourceFormatCcda
	})).Return(&healthlake.ListDataTransformationProfilesOutput{}, nil)

	firstPage := mock.MatchedBy(func(in *healthlake.ListDataTransformationProfilesInput) bool {
		return in.NextToken == nil && in.SourceFormat == healthlaketypes.SourceFormatCcda
	})
	secondPage := mock.MatchedBy(func(in *healthlake.ListDataTransformationProfilesInput) bool {
		return aws.ToString(in.NextToken) == "hldtp-page-2" && in.SourceFormat == healthlaketypes.SourceFormatCcda
	})

	page1 := &healthlake.ListDataTransformationProfilesOutput{
		Items: []healthlaketypes.DataTransformationProfileSummary{
			{
				ProfileId:     ptr.String("hldtp-id-0"),
				ProfileName:   ptr.String("hldtp-name-0"),
				SourceFormat:  "hldtp-source-format-0",
				TargetFormat:  "hldtp-target-format-0",
				LastUpdatedAt: &now,
			},
		},
		NextToken: ptr.String("hldtp-page-2"),
	}
	mockSvc.On("ListDataTransformationProfiles", mock.Anything, firstPage).Return(page1, nil).Once()

	page2 := &healthlake.ListDataTransformationProfilesOutput{
		Items: []healthlaketypes.DataTransformationProfileSummary{
			{
				ProfileId:     ptr.String("hldtp-id-1"),
				ProfileName:   ptr.String("hldtp-name-1"),
				SourceFormat:  "hldtp-source-format-1",
				TargetFormat:  "hldtp-target-format-1",
				LastUpdatedAt: &now,
			},
		},
	}
	mockSvc.On("ListDataTransformationProfiles", mock.Anything, secondPage).Return(page2, nil).Once()

	lister := HealthLakeDataTransformationProfileLister{mockSvc: mockSvc}

	resources, err := lister.List(context.TODO(), testListerOpts)
	a.NoError(err)
	a.Len(resources, 2)

	r := resources[0].(*HealthLakeDataTransformationProfile)
	a.Equal("hldtp-id-0", aws.ToString(r.ID))
	a.Equal("hldtp-name-0", aws.ToString(r.Name))
	a.Equal("hldtp-source-format-0", r.SourceFormat)
	a.Equal("hldtp-target-format-0", r.TargetFormat)
	a.Equal(now, *r.LastUpdatedAt)

	r = resources[1].(*HealthLakeDataTransformationProfile)
	a.Equal("hldtp-id-1", aws.ToString(r.ID))
	a.Equal("hldtp-name-1", aws.ToString(r.Name))
	a.Equal("hldtp-source-format-1", r.SourceFormat)
	a.Equal("hldtp-target-format-1", r.TargetFormat)
	a.Equal(now, *r.LastUpdatedAt)

	mockSvc.AssertExpectations(t)
}
