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

type mockLocationPlaceIndexClient struct {
	mock.Mock
}

func (m *mockLocationPlaceIndexClient) ListPlaceIndexes(
	ctx context.Context, params *location.ListPlaceIndexesInput, _ ...func(*location.Options),
) (*location.ListPlaceIndexesOutput, error) {
	args := m.Called(ctx, params)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*location.ListPlaceIndexesOutput), args.Error(1)
}

func (m *mockLocationPlaceIndexClient) DeletePlaceIndex(
	ctx context.Context, params *location.DeletePlaceIndexInput, _ ...func(*location.Options),
) (*location.DeletePlaceIndexOutput, error) {
	args := m.Called(ctx, params)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*location.DeletePlaceIndexOutput), args.Error(1)
}

func Test_Mock_LocationPlaceIndex_List(t *testing.T) {
	a := assert.New(t)
	now := time.Now().UTC().Truncate(time.Second)

	mockSvc := new(mockLocationPlaceIndexClient)
	firstPage := mock.MatchedBy(func(in *location.ListPlaceIndexesInput) bool {
		return in.NextToken == nil
	})
	secondPage := mock.MatchedBy(func(in *location.ListPlaceIndexesInput) bool {
		return ptr.ToString(in.NextToken) == "LocationPlaceIndex-page-2"
	})

	page1 := &location.ListPlaceIndexesOutput{
		Entries: []locationtypes.ListPlaceIndexesResponseEntry{{
			IndexName:   ptr.String("test-name"),
			DataSource:  ptr.String("Esri"),
			Description: ptr.String("test-description"),
			CreateTime:  ptr.Time(now),
			UpdateTime:  ptr.Time(now),
		}},
		NextToken: ptr.String("LocationPlaceIndex-page-2"),
	}
	page2 := &location.ListPlaceIndexesOutput{
		Entries: []locationtypes.ListPlaceIndexesResponseEntry{{
			IndexName: ptr.String("test-name-2"),
		}},
	}

	mockSvc.On("ListPlaceIndexes", mock.Anything, firstPage).Return(page1, nil).Once()
	mockSvc.On("ListPlaceIndexes", mock.Anything, secondPage).Return(page2, nil).Once()

	lister := LocationPlaceIndexLister{mockSvc: mockSvc}

	resources, err := lister.List(context.TODO(), testListerOpts)
	a.Nil(err)
	a.Len(resources, 2)

	first := resources[0].(*LocationPlaceIndex)
	a.Equal("test-name", *first.Name)
	a.Equal("Esri", *first.DataSource)
	a.Equal("test-description", *first.Description)
	a.Equal(now, *first.CreatedAt)
	a.Equal(now, *first.UpdatedAt)

	second := resources[1].(*LocationPlaceIndex)
	a.Equal("test-name-2", *second.Name)
	mockSvc.AssertExpectations(t)
}

func Test_Mock_LocationPlaceIndex_Remove(t *testing.T) {
	a := assert.New(t)
	now := time.Now().UTC().Truncate(time.Second)

	mockSvc := new(mockLocationPlaceIndexClient)
	resource := LocationPlaceIndex{
		svc:         mockSvc,
		Name:        ptr.String("test-name"),
		DataSource:  ptr.String("Esri"),
		Description: ptr.String("test-description"),
		CreatedAt:   ptr.Time(now),
		UpdatedAt:   ptr.Time(now),
	}

	mockSvc.On("DeletePlaceIndex", mock.Anything, &location.DeletePlaceIndexInput{
		IndexName: resource.Name,
	}).Return(&location.DeletePlaceIndexOutput{}, nil)

	err := resource.Remove(context.TODO())
	a.Nil(err)
	mockSvc.AssertExpectations(t)
}

func Test_LocationPlaceIndex_Properties(t *testing.T) {
	a := assert.New(t)
	now := time.Now().UTC().Truncate(time.Second)

	resource := LocationPlaceIndex{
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
