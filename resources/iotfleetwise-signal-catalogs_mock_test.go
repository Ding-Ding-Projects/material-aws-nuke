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

type mockIoTFleetWiseSignalCatalogClient struct {
	mock.Mock
}

func (m *mockIoTFleetWiseSignalCatalogClient) ListSignalCatalogs(
	ctx context.Context, params *iotfleetwise.ListSignalCatalogsInput, _ ...func(*iotfleetwise.Options),
) (*iotfleetwise.ListSignalCatalogsOutput, error) {
	args := m.Called(ctx, params)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*iotfleetwise.ListSignalCatalogsOutput), args.Error(1)
}

func (m *mockIoTFleetWiseSignalCatalogClient) DeleteSignalCatalog(
	ctx context.Context, params *iotfleetwise.DeleteSignalCatalogInput, _ ...func(*iotfleetwise.Options),
) (*iotfleetwise.DeleteSignalCatalogOutput, error) {
	args := m.Called(ctx, params)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*iotfleetwise.DeleteSignalCatalogOutput), args.Error(1)
}

func Test_Mock_IoTFleetWiseSignalCatalog_List(t *testing.T) {
	a := assert.New(t)
	now := time.Now().UTC().Truncate(time.Second)

	mockSvc := new(mockIoTFleetWiseSignalCatalogClient)
	firstPage := mock.MatchedBy(func(in *iotfleetwise.ListSignalCatalogsInput) bool {
		return in.NextToken == nil
	})
	secondPage := mock.MatchedBy(func(in *iotfleetwise.ListSignalCatalogsInput) bool {
		return ptr.ToString(in.NextToken) == "IoTFleetWiseSignalCatalog-page-2"
	})

	page1 := &iotfleetwise.ListSignalCatalogsOutput{
		Summaries: []iotfleetwisetypes.SignalCatalogSummary{{
			Name:         ptr.String("test-name"),
			Arn:          ptr.String("test-arn"),
			CreationTime: ptr.Time(now),
		}},
		NextToken: ptr.String("IoTFleetWiseSignalCatalog-page-2"),
	}
	page2 := &iotfleetwise.ListSignalCatalogsOutput{
		Summaries: []iotfleetwisetypes.SignalCatalogSummary{{
			Name: ptr.String("test-name-2"),
		}},
	}

	mockSvc.On("ListSignalCatalogs", mock.Anything, firstPage).Return(page1, nil).Once()
	mockSvc.On("ListSignalCatalogs", mock.Anything, secondPage).Return(page2, nil).Once()

	lister := IoTFleetWiseSignalCatalogLister{mockSvc: mockSvc}

	resources, err := lister.List(context.TODO(), testListerOpts)
	a.Nil(err)
	a.Len(resources, 2)

	first := resources[0].(*IoTFleetWiseSignalCatalog)
	a.Equal("test-name", *first.Name)
	a.Equal("test-arn", *first.ARN)
	a.Equal(now, *first.CreatedAt)

	second := resources[1].(*IoTFleetWiseSignalCatalog)
	a.Equal("test-name-2", *second.Name)
	mockSvc.AssertExpectations(t)
}

func Test_Mock_IoTFleetWiseSignalCatalog_Remove(t *testing.T) {
	a := assert.New(t)
	now := time.Now().UTC().Truncate(time.Second)

	mockSvc := new(mockIoTFleetWiseSignalCatalogClient)
	resource := IoTFleetWiseSignalCatalog{
		svc:       mockSvc,
		Name:      ptr.String("test-name"),
		ARN:       ptr.String("test-arn"),
		CreatedAt: ptr.Time(now),
	}

	mockSvc.On("DeleteSignalCatalog", mock.Anything, &iotfleetwise.DeleteSignalCatalogInput{
		Name: resource.Name,
	}).Return(&iotfleetwise.DeleteSignalCatalogOutput{}, nil)

	err := resource.Remove(context.TODO())
	a.Nil(err)
	mockSvc.AssertExpectations(t)
}

func Test_IoTFleetWiseSignalCatalog_Properties(t *testing.T) {
	a := assert.New(t)
	now := time.Now().UTC().Truncate(time.Second)

	resource := IoTFleetWiseSignalCatalog{
		Name:      ptr.String("test-name"),
		ARN:       ptr.String("test-arn"),
		CreatedAt: ptr.Time(now),
	}

	props := resource.Properties()
	a.Equal("test-name", props.Get("Name"))
	a.Equal("test-arn", props.Get("ARN"))
	a.Equal(now.Format(time.RFC3339), props.Get("CreatedAt"))

	a.Equal("test-name", resource.String())
}
