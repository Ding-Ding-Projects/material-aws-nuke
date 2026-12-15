package resources

import (
	"context"
	"testing"
	"time"

	"github.com/gotidy/ptr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"github.com/aws/aws-sdk-go-v2/service/location"
	locationtypes "github.com/aws/aws-sdk-go-v2/service/location/types"
)

type mockLocationTrackerClient struct {
	mock.Mock
}

func (m *mockLocationTrackerClient) ListTrackers(
	ctx context.Context, params *location.ListTrackersInput, _ ...func(*location.Options),
) (*location.ListTrackersOutput, error) {
	args := m.Called(ctx, params)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*location.ListTrackersOutput), args.Error(1)
}

func (m *mockLocationTrackerClient) DeleteTracker(
	ctx context.Context, params *location.DeleteTrackerInput, _ ...func(*location.Options),
) (*location.DeleteTrackerOutput, error) {
	args := m.Called(ctx, params)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*location.DeleteTrackerOutput), args.Error(1)
}

func Test_Mock_LocationTracker_List(t *testing.T) {
	a := assert.New(t)
	now := time.Now().UTC().Truncate(time.Second)

	mockSvc := new(mockLocationTrackerClient)
	firstPage := mock.MatchedBy(func(in *location.ListTrackersInput) bool {
		return in.NextToken == nil
	})
	secondPage := mock.MatchedBy(func(in *location.ListTrackersInput) bool {
		return ptr.ToString(in.NextToken) == "LocationTracker-page-2"
	})

	page1 := &location.ListTrackersOutput{
		Entries: []locationtypes.ListTrackersResponseEntry{{
			TrackerName: ptr.String("test-name"),
			Description: ptr.String("test-description"),
			CreateTime:  ptr.Time(now),
			UpdateTime:  ptr.Time(now),
		}},
		NextToken: ptr.String("LocationTracker-page-2"),
	}
	page2 := &location.ListTrackersOutput{
		Entries: []locationtypes.ListTrackersResponseEntry{{
			TrackerName: ptr.String("test-name-2"),
		}},
	}

	mockSvc.On("ListTrackers", mock.Anything, firstPage).Return(page1, nil).Once()
	mockSvc.On("ListTrackers", mock.Anything, secondPage).Return(page2, nil).Once()

	lister := LocationTrackerLister{mockSvc: mockSvc}

	resources, err := lister.List(context.TODO(), testListerOpts)
	a.Nil(err)
	a.Len(resources, 2)

	first := resources[0].(*LocationTracker)
	a.Equal("test-name", *first.Name)
	a.Equal("test-description", *first.Description)
	a.Equal(now, *first.CreatedAt)
	a.Equal(now, *first.UpdatedAt)

	second := resources[1].(*LocationTracker)
	a.Equal("test-name-2", *second.Name)
	mockSvc.AssertExpectations(t)
}

func Test_Mock_LocationTracker_Remove(t *testing.T) {
	a := assert.New(t)
	now := time.Now().UTC().Truncate(time.Second)

	mockSvc := new(mockLocationTrackerClient)
	resource := LocationTracker{
		svc:         mockSvc,
		Name:        ptr.String("test-name"),
		Description: ptr.String("test-description"),
		CreatedAt:   ptr.Time(now),
		UpdatedAt:   ptr.Time(now),
	}

	mockSvc.On("DeleteTracker", mock.Anything, &location.DeleteTrackerInput{
		TrackerName: resource.Name,
	}).Return(&location.DeleteTrackerOutput{}, nil)

	err := resource.Remove(context.TODO())
	a.Nil(err)
	mockSvc.AssertExpectations(t)
}

func Test_LocationTracker_Properties(t *testing.T) {
	a := assert.New(t)
	now := time.Now().UTC().Truncate(time.Second)

	resource := LocationTracker{
		Name:        ptr.String("test-name"),
		Description: ptr.String("test-description"),
		CreatedAt:   ptr.Time(now),
		UpdatedAt:   ptr.Time(now),
	}

	props := resource.Properties()
	a.Equal("test-name", props.Get("Name"))
	a.Equal("test-description", props.Get("Description"))
	a.Equal(now.Format(time.RFC3339), props.Get("CreatedAt"))
	a.Equal(now.Format(time.RFC3339), props.Get("UpdatedAt"))

	a.Equal("test-name", resource.String())
}
