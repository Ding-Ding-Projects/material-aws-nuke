package resources

import (
	"context"
	"testing"
	"time"

	"github.com/gotidy/ptr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"github.com/aws/aws-sdk-go-v2/service/personalize"
	personalizetypes "github.com/aws/aws-sdk-go-v2/service/personalize/types"
)

type mockPersonalizeCampaignClient struct {
	mock.Mock
}

func (m *mockPersonalizeCampaignClient) ListCampaigns(ctx context.Context,
	params *personalize.ListCampaignsInput, _ ...func(*personalize.Options),
) (*personalize.ListCampaignsOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*personalize.ListCampaignsOutput), args.Error(1)
}

func (m *mockPersonalizeCampaignClient) ListTagsForResource(ctx context.Context,
	params *personalize.ListTagsForResourceInput, _ ...func(*personalize.Options),
) (*personalize.ListTagsForResourceOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*personalize.ListTagsForResourceOutput), args.Error(1)
}

func (m *mockPersonalizeCampaignClient) DeleteCampaign(ctx context.Context,
	params *personalize.DeleteCampaignInput, _ ...func(*personalize.Options),
) (*personalize.DeleteCampaignOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*personalize.DeleteCampaignOutput), args.Error(1)
}

func Test_Mock_PersonalizeCampaign_List(t *testing.T) {
	a := assert.New(t)
	testTime := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	mockSvc := new(mockPersonalizeCampaignClient)

	mockSvc.On("ListCampaigns", mock.Anything, mock.MatchedBy(func(in *personalize.ListCampaignsInput) bool {
		return in.NextToken == nil
	})).Return(&personalize.ListCampaignsOutput{
		Campaigns: []personalizetypes.CampaignSummary{
			{
				Name:                ptr.String("name-1"),
				CampaignArn:         ptr.String("arn-1"),
				Status:              ptr.String("ACTIVE"),
				CreationDateTime:    &testTime,
				LastUpdatedDateTime: &testTime,
			},
		},
		NextToken: ptr.String(mockNextPageToken),
	}, nil).Once()

	mockSvc.On("ListCampaigns", mock.Anything, mock.MatchedBy(func(in *personalize.ListCampaignsInput) bool {
		return ptr.ToString(in.NextToken) == mockNextPageToken
	})).Return(&personalize.ListCampaignsOutput{
		Campaigns: []personalizetypes.CampaignSummary{
			{
				Name:                ptr.String("name-2"),
				CampaignArn:         ptr.String("arn-2"),
				Status:              ptr.String("ACTIVE"),
				CreationDateTime:    &testTime,
				LastUpdatedDateTime: &testTime,
			},
		},
	}, nil).Once()

	mockSvc.On("ListTagsForResource", mock.Anything, &personalize.ListTagsForResourceInput{
		ResourceArn: ptr.String("arn-1"),
	}).Return(&personalize.ListTagsForResourceOutput{
		Tags: []personalizetypes.Tag{{TagKey: ptr.String("Environment"), TagValue: ptr.String("test")}},
	}, nil)

	mockSvc.On("ListTagsForResource", mock.Anything, &personalize.ListTagsForResourceInput{
		ResourceArn: ptr.String("arn-2"),
	}).Return(&personalize.ListTagsForResourceOutput{
		Tags: []personalizetypes.Tag{{TagKey: ptr.String("Environment"), TagValue: ptr.String("test")}},
	}, nil)

	lister := PersonalizeCampaignLister{mockSvc: mockSvc}

	resources, err := lister.List(context.TODO(), testListerOpts)
	a.Nil(err)
	a.Len(resources, 2)

	first := resources[0].(*PersonalizeCampaign)
	a.Equal("name-1", ptr.ToString(first.Name))
	a.Equal("arn-1", ptr.ToString(first.ARN))
	a.Equal("ACTIVE", ptr.ToString(first.Status))
	a.Equal("test", first.Tags["Environment"])

	second := resources[1].(*PersonalizeCampaign)
	a.Equal("name-2", second.String())

	mockSvc.AssertExpectations(t)
}

func Test_Mock_PersonalizeCampaign_Remove(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockPersonalizeCampaignClient)

	resource := PersonalizeCampaign{
		svc: mockSvc,
		ARN: ptr.String("arn-1"),
	}

	mockSvc.On("DeleteCampaign", mock.Anything, &personalize.DeleteCampaignInput{
		CampaignArn: resource.ARN,
	}).Return(&personalize.DeleteCampaignOutput{}, nil)

	err := resource.Remove(context.TODO())
	a.Nil(err)
	mockSvc.AssertExpectations(t)
}

func Test_PersonalizeCampaign_Properties(t *testing.T) {
	a := assert.New(t)
	testTime := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)

	resource := PersonalizeCampaign{
		Name:          ptr.String("name-1"),
		ARN:           ptr.String("arn-1"),
		Status:        ptr.String("ACTIVE"),
		CreatedAt:     &testTime,
		LastUpdatedAt: &testTime,
		Tags:          map[string]string{"Environment": "test"},
	}

	props := resource.Properties()
	a.Equal("name-1", props.Get("Name"))
	a.Equal("arn-1", props.Get("ARN"))
	a.Equal("ACTIVE", props.Get("Status"))
	a.Equal(testTime.Format(time.RFC3339), props.Get("CreatedAt"))
	a.Equal(testTime.Format(time.RFC3339), props.Get("LastUpdatedAt"))
	a.Equal("test", props.Get("tag:Environment"))
}

func Test_PersonalizeCampaign_String(t *testing.T) {
	a := assert.New(t)

	resource := PersonalizeCampaign{
		Name: ptr.String("name-1"),
	}

	a.Equal("name-1", resource.String())
}

func Test_PersonalizeCampaign_Filter(t *testing.T) {
	cases := []struct {
		name      string
		resource  PersonalizeCampaign
		expectErr bool
	}{
		{
			name:      "PersonalizeCampaign active",
			resource:  PersonalizeCampaign{Status: ptr.String("ACTIVE")},
			expectErr: false,
		},
		{
			name:      "PersonalizeCampaign delete pending",
			resource:  PersonalizeCampaign{Status: ptr.String("DELETE PENDING")},
			expectErr: true,
		},
		{
			name:      "PersonalizeCampaign delete in progress",
			resource:  PersonalizeCampaign{Status: ptr.String("DELETE IN_PROGRESS")},
			expectErr: true,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.resource.Filter()
			if tc.expectErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}
