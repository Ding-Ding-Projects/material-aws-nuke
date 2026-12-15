package resources

import (
	"context"
	"testing"

	"github.com/gotidy/ptr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"github.com/aws/aws-sdk-go-v2/service/groundstation"
	groundstationtypes "github.com/aws/aws-sdk-go-v2/service/groundstation/types"
)

type mockGroundStationMissionProfileClient struct {
	mock.Mock
}

func (m *mockGroundStationMissionProfileClient) ListMissionProfiles(
	ctx context.Context, params *groundstation.ListMissionProfilesInput, _ ...func(*groundstation.Options),
) (*groundstation.ListMissionProfilesOutput, error) {
	args := m.Called(ctx, params)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*groundstation.ListMissionProfilesOutput), args.Error(1)
}

func (m *mockGroundStationMissionProfileClient) DeleteMissionProfile(
	ctx context.Context, params *groundstation.DeleteMissionProfileInput, _ ...func(*groundstation.Options),
) (*groundstation.DeleteMissionProfileOutput, error) {
	args := m.Called(ctx, params)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*groundstation.DeleteMissionProfileOutput), args.Error(1)
}

func Test_Mock_GroundStationMissionProfile_List(t *testing.T) {
	a := assert.New(t)

	mockSvc := new(mockGroundStationMissionProfileClient)
	firstPage := mock.MatchedBy(func(in *groundstation.ListMissionProfilesInput) bool {
		return in.NextToken == nil
	})
	secondPage := mock.MatchedBy(func(in *groundstation.ListMissionProfilesInput) bool {
		return ptr.ToString(in.NextToken) == "GroundStationMissionProfile-page-2"
	})

	page1 := &groundstation.ListMissionProfilesOutput{
		MissionProfileList: []groundstationtypes.MissionProfileListItem{{
			MissionProfileId:  ptr.String("test-id"),
			Name:              ptr.String("test-name"),
			MissionProfileArn: ptr.String("test-arn"),
			Region:            ptr.String("us-east-2"),
		}},
		NextToken: ptr.String("GroundStationMissionProfile-page-2"),
	}
	page2 := &groundstation.ListMissionProfilesOutput{
		MissionProfileList: []groundstationtypes.MissionProfileListItem{{
			MissionProfileId: ptr.String("test-id-2"),
		}},
	}

	mockSvc.On("ListMissionProfiles", mock.Anything, firstPage).Return(page1, nil).Once()
	mockSvc.On("ListMissionProfiles", mock.Anything, secondPage).Return(page2, nil).Once()

	lister := GroundStationMissionProfileLister{mockSvc: mockSvc}

	resources, err := lister.List(context.TODO(), testListerOpts)
	a.Nil(err)
	a.Len(resources, 2)

	first := resources[0].(*GroundStationMissionProfile)
	a.Equal("test-id", *first.ID)
	a.Equal("test-name", *first.Name)
	a.Equal("test-arn", *first.ARN)
	a.Equal("us-east-2", *first.Region)

	second := resources[1].(*GroundStationMissionProfile)
	a.Equal("test-id-2", *second.ID)
	mockSvc.AssertExpectations(t)
}

func Test_Mock_GroundStationMissionProfile_Remove(t *testing.T) {
	a := assert.New(t)

	mockSvc := new(mockGroundStationMissionProfileClient)
	resource := GroundStationMissionProfile{
		svc:    mockSvc,
		ID:     ptr.String("test-id"),
		Name:   ptr.String("test-name"),
		ARN:    ptr.String("test-arn"),
		Region: ptr.String("us-east-2"),
	}

	mockSvc.On("DeleteMissionProfile", mock.Anything, &groundstation.DeleteMissionProfileInput{
		MissionProfileId: resource.ID,
	}).Return(&groundstation.DeleteMissionProfileOutput{}, nil)

	err := resource.Remove(context.TODO())
	a.Nil(err)
	mockSvc.AssertExpectations(t)
}

func Test_GroundStationMissionProfile_Properties(t *testing.T) {
	a := assert.New(t)
	resource := GroundStationMissionProfile{
		ID:     ptr.String("test-id"),
		Name:   ptr.String("test-name"),
		ARN:    ptr.String("test-arn"),
		Region: ptr.String("us-east-2"),
	}

	props := resource.Properties()
	a.Equal("test-id", props.Get("ID"))
	a.Equal("test-name", props.Get("Name"))
	a.Equal("test-arn", props.Get("ARN"))
	a.Equal("us-east-2", props.Get("Region"))

	a.Equal("test-name", resource.String())
}
