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

type mockLocationMapClient struct {
	mock.Mock
}

func (m *mockLocationMapClient) ListMaps(
	ctx context.Context, params *location.ListMapsInput, _ ...func(*location.Options),
) (*location.ListMapsOutput, error) {
	args := m.Called(ctx, params)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*location.ListMapsOutput), args.Error(1)
}

func (m *mockLocationMapClient) DeleteMap(
	ctx context.Context, params *location.DeleteMapInput, _ ...func(*location.Options),
) (*location.DeleteMapOutput, error) {
	args := m.Called(ctx, params)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*location.DeleteMapOutput), args.Error(1)
}

func Test_Mock_LocationMap_List(t *testing.T) {
	a := assert.New(t)
	now := time.Now().UTC().Truncate(time.Second)

	mockSvc := new(mockLocationMapClient)
	firstPage := mock.MatchedBy(func(in *location.ListMapsInput) bool {
		return in.NextToken == nil
	})
	secondPage := mock.MatchedBy(func(in *location.ListMapsInput) bool {
		return ptr.ToString(in.NextToken) == "LocationMap-page-2"
	})

	page1 := &location.ListMapsOutput{
		Entries: []locationtypes.ListMapsResponseEntry{{
			MapName:     ptr.String("test-name"),
			DataSource:  ptr.String("Esri"),
			Description: ptr.String("test-description"),
			CreateTime:  ptr.Time(now),
			UpdateTime:  ptr.Time(now),
		}},
		NextToken: ptr.String("LocationMap-page-2"),
	}
	page2 := &location.ListMapsOutput{
		Entries: []locationtypes.ListMapsResponseEntry{{
			MapName: ptr.String("test-name-2"),
		}},
	}

	mockSvc.On("ListMaps", mock.Anything, firstPage).Return(page1, nil).Once()
	mockSvc.On("ListMaps", mock.Anything, secondPage).Return(page2, nil).Once()

	lister := LocationMapLister{mockSvc: mockSvc}

	resources, err := lister.List(context.TODO(), testListerOpts)
	a.Nil(err)
	a.Len(resources, 2)

	first := resources[0].(*LocationMap)
	a.Equal("test-name", *first.Name)
	a.Equal("Esri", *first.DataSource)
	a.Equal("test-description", *first.Description)
	a.Equal(now, *first.CreatedAt)
	a.Equal(now, *first.UpdatedAt)

	second := resources[1].(*LocationMap)
	a.Equal("test-name-2", *second.Name)
	mockSvc.AssertExpectations(t)
}

func Test_Mock_LocationMap_Remove(t *testing.T) {
	a := assert.New(t)
	now := time.Now().UTC().Truncate(time.Second)

	mockSvc := new(mockLocationMapClient)
	resource := LocationMap{
		svc:         mockSvc,
		Name:        ptr.String("test-name"),
		DataSource:  ptr.String("Esri"),
		Description: ptr.String("test-description"),
		CreatedAt:   ptr.Time(now),
		UpdatedAt:   ptr.Time(now),
	}

	mockSvc.On("DeleteMap", mock.Anything, &location.DeleteMapInput{
		MapName: resource.Name,
	}).Return(&location.DeleteMapOutput{}, nil)

	err := resource.Remove(context.TODO())
	a.Nil(err)
	mockSvc.AssertExpectations(t)
}

func Test_LocationMap_Properties(t *testing.T) {
	a := assert.New(t)
	now := time.Now().UTC().Truncate(time.Second)

	resource := LocationMap{
		Name:        ptr.String("test-name"),
		DataSource:  ptr.String("Esri"),
		Description: ptr.String("test-description"),
		CreatedAt:   ptr.Time(now),
		UpdatedAt:   ptr.Time(now),
	}

	props := resource.Properties()
	a.Equal("test-name", props.Get("Name"))
	a.Equal("Esri", props.Get("DataSource"))
	a.Equal("test-description", props.Get("Description"))
	a.Equal(now.Format(time.RFC3339), props.Get("CreatedAt"))
	a.Equal(now.Format(time.RFC3339), props.Get("UpdatedAt"))

	a.Equal("test-name", resource.String())
}
