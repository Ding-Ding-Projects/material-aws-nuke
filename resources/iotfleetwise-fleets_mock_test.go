package resources

import (
	"context"
	"testing"
	"time"

	"github.com/gotidy/ptr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"github.com/aws/aws-sdk-go-v2/service/iotfleetwise"
	iotfleetwisetypes "github.com/aws/aws-sdk-go-v2/service/iotfleetwise/types"
)

type mockIoTFleetWiseFleetClient struct {
	mock.Mock
}

func (m *mockIoTFleetWiseFleetClient) ListFleets(
	ctx context.Context, params *iotfleetwise.ListFleetsInput, _ ...func(*iotfleetwise.Options),
) (*iotfleetwise.ListFleetsOutput, error) {
	args := m.Called(ctx, params)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*iotfleetwise.ListFleetsOutput), args.Error(1)
}

func (m *mockIoTFleetWiseFleetClient) DeleteFleet(
	ctx context.Context, params *iotfleetwise.DeleteFleetInput, _ ...func(*iotfleetwise.Options),
) (*iotfleetwise.DeleteFleetOutput, error) {
	args := m.Called(ctx, params)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*iotfleetwise.DeleteFleetOutput), args.Error(1)
}

func Test_Mock_IoTFleetWiseFleet_List(t *testing.T) {
	a := assert.New(t)
	now := time.Now().UTC().Truncate(time.Second)

	mockSvc := new(mockIoTFleetWiseFleetClient)
	firstPage := mock.MatchedBy(func(in *iotfleetwise.ListFleetsInput) bool {
		return in.NextToken == nil
	})
	secondPage := mock.MatchedBy(func(in *iotfleetwise.ListFleetsInput) bool {
		return ptr.ToString(in.NextToken) == "IoTFleetWiseFleet-page-2"
	})

	page1 := &iotfleetwise.ListFleetsOutput{
		FleetSummaries: []iotfleetwisetypes.FleetSummary{{
			Id:               ptr.String("test-id"),
			Arn:              ptr.String("test-arn"),
			SignalCatalogArn: ptr.String("test-signal-catalog-arn"),
			Description:      ptr.String("test-description"),
			CreationTime:     ptr.Time(now),
		}},
		NextToken: ptr.String("IoTFleetWiseFleet-page-2"),
	}
	page2 := &iotfleetwise.ListFleetsOutput{
		FleetSummaries: []iotfleetwisetypes.FleetSummary{{
			Id: ptr.String("test-id-2"),
		}},
	}

	mockSvc.On("ListFleets", mock.Anything, firstPage).Return(page1, nil).Once()
	mockSvc.On("ListFleets", mock.Anything, secondPage).Return(page2, nil).Once()

	lister := IoTFleetWiseFleetLister{mockSvc: mockSvc}

	resources, err := lister.List(context.TODO(), testListerOpts)
	a.Nil(err)
	a.Len(resources, 2)

	first := resources[0].(*IoTFleetWiseFleet)
	a.Equal("test-id", *first.ID)
	a.Equal("test-arn", *first.ARN)
	a.Equal("test-signal-catalog-arn", *first.SignalCatalogARN)
	a.Equal("test-description", *first.Description)
	a.Equal(now, *first.CreatedAt)

	second := resources[1].(*IoTFleetWiseFleet)
	a.Equal("test-id-2", *second.ID)
	mockSvc.AssertExpectations(t)
}

func Test_Mock_IoTFleetWiseFleet_Remove(t *testing.T) {
	a := assert.New(t)
	now := time.Now().UTC().Truncate(time.Second)

	mockSvc := new(mockIoTFleetWiseFleetClient)
	resource := IoTFleetWiseFleet{
		svc:              mockSvc,
		ID:               ptr.String("test-id"),
		ARN:              ptr.String("test-arn"),
		SignalCatalogARN: ptr.String("test-signal-catalog-arn"),
		Description:      ptr.String("test-description"),
		CreatedAt:        ptr.Time(now),
	}

	mockSvc.On("DeleteFleet", mock.Anything, &iotfleetwise.DeleteFleetInput{
		FleetId: resource.ID,
	}).Return(&iotfleetwise.DeleteFleetOutput{}, nil)

	err := resource.Remove(context.TODO())
	a.Nil(err)
	mockSvc.AssertExpectations(t)
}

func Test_IoTFleetWiseFleet_Properties(t *testing.T) {
	a := assert.New(t)
	now := time.Now().UTC().Truncate(time.Second)

	resource := IoTFleetWiseFleet{
		ID:               ptr.String("test-id"),
		ARN:              ptr.String("test-arn"),
		SignalCatalogARN: ptr.String("test-signal-catalog-arn"),
		Description:      ptr.String("test-description"),
		CreatedAt:        ptr.Time(now),
	}

	props := resource.Properties()
	a.Equal("test-id", props.Get("ID"))
	a.Equal("test-arn", props.Get("ARN"))
	a.Equal("test-signal-catalog-arn", props.Get("SignalCatalogARN"))
	a.Equal("test-description", props.Get("Description"))
	a.Equal(now.Format(time.RFC3339), props.Get("CreatedAt"))

	a.Equal("test-id", resource.String())
}
