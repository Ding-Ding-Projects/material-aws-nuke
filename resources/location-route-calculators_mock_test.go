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

type mockLocationRouteCalculatorClient struct {
	mock.Mock
}

func (m *mockLocationRouteCalculatorClient) ListRouteCalculators(
	ctx context.Context, params *location.ListRouteCalculatorsInput, _ ...func(*location.Options),
) (*location.ListRouteCalculatorsOutput, error) {
	args := m.Called(ctx, params)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*location.ListRouteCalculatorsOutput), args.Error(1)
}

func (m *mockLocationRouteCalculatorClient) DeleteRouteCalculator(
	ctx context.Context, params *location.DeleteRouteCalculatorInput, _ ...func(*location.Options),
) (*location.DeleteRouteCalculatorOutput, error) {
	args := m.Called(ctx, params)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*location.DeleteRouteCalculatorOutput), args.Error(1)
}

func Test_Mock_LocationRouteCalculator_List(t *testing.T) {
	a := assert.New(t)
	now := time.Now().UTC().Truncate(time.Second)

	mockSvc := new(mockLocationRouteCalculatorClient)
	firstPage := mock.MatchedBy(func(in *location.ListRouteCalculatorsInput) bool {
		return in.NextToken == nil
	})
	secondPage := mock.MatchedBy(func(in *location.ListRouteCalculatorsInput) bool {
		return ptr.ToString(in.NextToken) == "LocationRouteCalculator-page-2"
	})

	page1 := &location.ListRouteCalculatorsOutput{
		Entries: []locationtypes.ListRouteCalculatorsResponseEntry{{
			CalculatorName: ptr.String("test-name"),
			DataSource:     ptr.String("Esri"),
			Description:    ptr.String("test-description"),
			CreateTime:     ptr.Time(now),
			UpdateTime:     ptr.Time(now),
		}},
		NextToken: ptr.String("LocationRouteCalculator-page-2"),
	}
	page2 := &location.ListRouteCalculatorsOutput{
		Entries: []locationtypes.ListRouteCalculatorsResponseEntry{{
			CalculatorName: ptr.String("test-name-2"),
		}},
	}

	mockSvc.On("ListRouteCalculators", mock.Anything, firstPage).Return(page1, nil).Once()
	mockSvc.On("ListRouteCalculators", mock.Anything, secondPage).Return(page2, nil).Once()

	lister := LocationRouteCalculatorLister{mockSvc: mockSvc}

	resources, err := lister.List(context.TODO(), testListerOpts)
	a.Nil(err)
	a.Len(resources, 2)

	first := resources[0].(*LocationRouteCalculator)
	a.Equal("test-name", *first.Name)
	a.Equal("Esri", *first.DataSource)
	a.Equal("test-description", *first.Description)
	a.Equal(now, *first.CreatedAt)
	a.Equal(now, *first.UpdatedAt)

	second := resources[1].(*LocationRouteCalculator)
	a.Equal("test-name-2", *second.Name)
	mockSvc.AssertExpectations(t)
}

func Test_Mock_LocationRouteCalculator_Remove(t *testing.T) {
	a := assert.New(t)
	now := time.Now().UTC().Truncate(time.Second)

	mockSvc := new(mockLocationRouteCalculatorClient)
	resource := LocationRouteCalculator{
		svc:         mockSvc,
		Name:        ptr.String("test-name"),
		DataSource:  ptr.String("Esri"),
		Description: ptr.String("test-description"),
		CreatedAt:   ptr.Time(now),
		UpdatedAt:   ptr.Time(now),
	}

	mockSvc.On("DeleteRouteCalculator", mock.Anything, &location.DeleteRouteCalculatorInput{
		CalculatorName: resource.Name,
	}).Return(&location.DeleteRouteCalculatorOutput{}, nil)

	err := resource.Remove(context.TODO())
	a.Nil(err)
	mockSvc.AssertExpectations(t)
}

func Test_LocationRouteCalculator_Properties(t *testing.T) {
	a := assert.New(t)
	now := time.Now().UTC().Truncate(time.Second)

	resource := LocationRouteCalculator{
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
