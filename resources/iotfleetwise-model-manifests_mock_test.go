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

type mockIoTFleetWiseModelManifestClient struct {
	mock.Mock
}

func (m *mockIoTFleetWiseModelManifestClient) ListModelManifests(
	ctx context.Context, params *iotfleetwise.ListModelManifestsInput, _ ...func(*iotfleetwise.Options),
) (*iotfleetwise.ListModelManifestsOutput, error) {
	args := m.Called(ctx, params)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*iotfleetwise.ListModelManifestsOutput), args.Error(1)
}

func (m *mockIoTFleetWiseModelManifestClient) DeleteModelManifest(
	ctx context.Context, params *iotfleetwise.DeleteModelManifestInput, _ ...func(*iotfleetwise.Options),
) (*iotfleetwise.DeleteModelManifestOutput, error) {
	args := m.Called(ctx, params)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*iotfleetwise.DeleteModelManifestOutput), args.Error(1)
}

func Test_Mock_IoTFleetWiseModelManifest_List(t *testing.T) {
	a := assert.New(t)
	now := time.Now().UTC().Truncate(time.Second)

	mockSvc := new(mockIoTFleetWiseModelManifestClient)
	firstPage := mock.MatchedBy(func(in *iotfleetwise.ListModelManifestsInput) bool {
		return in.NextToken == nil
	})
	secondPage := mock.MatchedBy(func(in *iotfleetwise.ListModelManifestsInput) bool {
		return ptr.ToString(in.NextToken) == "IoTFleetWiseModelManifest-page-2"
	})

	page1 := &iotfleetwise.ListModelManifestsOutput{
		Summaries: []iotfleetwisetypes.ModelManifestSummary{{
			Name:             ptr.String("test-name"),
			Arn:              ptr.String("test-arn"),
			Status:           iotfleetwisetypes.ManifestStatusActive,
			SignalCatalogArn: ptr.String("test-signal-catalog-arn"),
			CreationTime:     ptr.Time(now),
		}},
		NextToken: ptr.String("IoTFleetWiseModelManifest-page-2"),
	}
	page2 := &iotfleetwise.ListModelManifestsOutput{
		Summaries: []iotfleetwisetypes.ModelManifestSummary{{
			Name: ptr.String("test-name-2"),
		}},
	}

	mockSvc.On("ListModelManifests", mock.Anything, firstPage).Return(page1, nil).Once()
	mockSvc.On("ListModelManifests", mock.Anything, secondPage).Return(page2, nil).Once()

	lister := IoTFleetWiseModelManifestLister{mockSvc: mockSvc}

	resources, err := lister.List(context.TODO(), testListerOpts)
	a.Nil(err)
	a.Len(resources, 2)

	first := resources[0].(*IoTFleetWiseModelManifest)
	a.Equal("test-name", *first.Name)
	a.Equal("test-arn", *first.ARN)
	a.Equal(string(iotfleetwisetypes.ManifestStatusActive), first.Status)
	a.Equal("test-signal-catalog-arn", *first.SignalCatalogARN)
	a.Equal(now, *first.CreatedAt)

	second := resources[1].(*IoTFleetWiseModelManifest)
	a.Equal("test-name-2", *second.Name)
	mockSvc.AssertExpectations(t)
}

func Test_Mock_IoTFleetWiseModelManifest_Remove(t *testing.T) {
	a := assert.New(t)
	now := time.Now().UTC().Truncate(time.Second)

	mockSvc := new(mockIoTFleetWiseModelManifestClient)
	resource := IoTFleetWiseModelManifest{
		svc:              mockSvc,
		Name:             ptr.String("test-name"),
		ARN:              ptr.String("test-arn"),
		Status:           string(iotfleetwisetypes.ManifestStatusActive),
		SignalCatalogARN: ptr.String("test-signal-catalog-arn"),
		CreatedAt:        ptr.Time(now),
	}

	mockSvc.On("DeleteModelManifest", mock.Anything, &iotfleetwise.DeleteModelManifestInput{
		Name: resource.Name,
	}).Return(&iotfleetwise.DeleteModelManifestOutput{}, nil)

	err := resource.Remove(context.TODO())
	a.Nil(err)
	mockSvc.AssertExpectations(t)
}

func Test_IoTFleetWiseModelManifest_Properties(t *testing.T) {
	a := assert.New(t)
	now := time.Now().UTC().Truncate(time.Second)

	resource := IoTFleetWiseModelManifest{
		Name:             ptr.String("test-name"),
		ARN:              ptr.String("test-arn"),
		Status:           string(iotfleetwisetypes.ManifestStatusActive),
		SignalCatalogARN: ptr.String("test-signal-catalog-arn"),
		CreatedAt:        ptr.Time(now),
	}

	props := resource.Properties()
	a.Equal("test-name", props.Get("Name"))
	a.Equal("test-arn", props.Get("ARN"))
	a.Equal(string(iotfleetwisetypes.ManifestStatusActive), props.Get("Status"))
	a.Equal("test-signal-catalog-arn", props.Get("SignalCatalogARN"))
	a.Equal(now.Format(time.RFC3339), props.Get("CreatedAt"))

	a.Equal("test-name", resource.String())
}
