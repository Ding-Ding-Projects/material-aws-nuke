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

type mockLocationGeofenceCollectionClient struct {
	mock.Mock
}

func (m *mockLocationGeofenceCollectionClient) ListGeofenceCollections(
	ctx context.Context, params *location.ListGeofenceCollectionsInput, _ ...func(*location.Options),
) (*location.ListGeofenceCollectionsOutput, error) {
	args := m.Called(ctx, params)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*location.ListGeofenceCollectionsOutput), args.Error(1)
}

func (m *mockLocationGeofenceCollectionClient) DeleteGeofenceCollection(
	ctx context.Context, params *location.DeleteGeofenceCollectionInput, _ ...func(*location.Options),
) (*location.DeleteGeofenceCollectionOutput, error) {
	args := m.Called(ctx, params)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*location.DeleteGeofenceCollectionOutput), args.Error(1)
}

func Test_Mock_LocationGeofenceCollection_List(t *testing.T) {
	a := assert.New(t)
	now := time.Now().UTC().Truncate(time.Second)

	mockSvc := new(mockLocationGeofenceCollectionClient)
	firstPage := mock.MatchedBy(func(in *location.ListGeofenceCollectionsInput) bool {
		return in.NextToken == nil
	})
	secondPage := mock.MatchedBy(func(in *location.ListGeofenceCollectionsInput) bool {
		return ptr.ToString(in.NextToken) == "LocationGeofenceCollection-page-2"
	})

	page1 := &location.ListGeofenceCollectionsOutput{
		Entries: []locationtypes.ListGeofenceCollectionsResponseEntry{{
			CollectionName: ptr.String("test-name"),
			Description:    ptr.String("test-description"),
			CreateTime:     ptr.Time(now),
			UpdateTime:     ptr.Time(now),
		}},
		NextToken: ptr.String("LocationGeofenceCollection-page-2"),
	}
	page2 := &location.ListGeofenceCollectionsOutput{
		Entries: []locationtypes.ListGeofenceCollectionsResponseEntry{{
			CollectionName: ptr.String("test-name-2"),
		}},
	}

	mockSvc.On("ListGeofenceCollections", mock.Anything, firstPage).Return(page1, nil).Once()
	mockSvc.On("ListGeofenceCollections", mock.Anything, secondPage).Return(page2, nil).Once()

	lister := LocationGeofenceCollectionLister{mockSvc: mockSvc}

	resources, err := lister.List(context.TODO(), testListerOpts)
	a.Nil(err)
	a.Len(resources, 2)

	first := resources[0].(*LocationGeofenceCollection)
	a.Equal("test-name", *first.Name)
	a.Equal("test-description", *first.Description)
	a.Equal(now, *first.CreatedAt)
	a.Equal(now, *first.UpdatedAt)

	second := resources[1].(*LocationGeofenceCollection)
	a.Equal("test-name-2", *second.Name)
	mockSvc.AssertExpectations(t)
}

func Test_Mock_LocationGeofenceCollection_Remove(t *testing.T) {
	a := assert.New(t)
	now := time.Now().UTC().Truncate(time.Second)

	mockSvc := new(mockLocationGeofenceCollectionClient)
	resource := LocationGeofenceCollection{
		svc:         mockSvc,
		Name:        ptr.String("test-name"),
		Description: ptr.String("test-description"),
		CreatedAt:   ptr.Time(now),
		UpdatedAt:   ptr.Time(now),
	}

	mockSvc.On("DeleteGeofenceCollection", mock.Anything, &location.DeleteGeofenceCollectionInput{
		CollectionName: resource.Name,
	}).Return(&location.DeleteGeofenceCollectionOutput{}, nil)

	err := resource.Remove(context.TODO())
	a.Nil(err)
	mockSvc.AssertExpectations(t)
}

func Test_LocationGeofenceCollection_Properties(t *testing.T) {
	a := assert.New(t)
	now := time.Now().UTC().Truncate(time.Second)

	resource := LocationGeofenceCollection{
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
