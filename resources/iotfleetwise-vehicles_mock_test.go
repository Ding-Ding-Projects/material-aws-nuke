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

type mockIoTFleetWiseVehicleClient struct {
	mock.Mock
}

func (m *mockIoTFleetWiseVehicleClient) ListVehicles(
	ctx context.Context, params *iotfleetwise.ListVehiclesInput, _ ...func(*iotfleetwise.Options),
) (*iotfleetwise.ListVehiclesOutput, error) {
	args := m.Called(ctx, params)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*iotfleetwise.ListVehiclesOutput), args.Error(1)
}

func (m *mockIoTFleetWiseVehicleClient) DeleteVehicle(
	ctx context.Context, params *iotfleetwise.DeleteVehicleInput, _ ...func(*iotfleetwise.Options),
) (*iotfleetwise.DeleteVehicleOutput, error) {
	args := m.Called(ctx, params)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*iotfleetwise.DeleteVehicleOutput), args.Error(1)
}

func Test_Mock_IoTFleetWiseVehicle_List(t *testing.T) {
	a := assert.New(t)
	now := time.Now().UTC().Truncate(time.Second)

	mockSvc := new(mockIoTFleetWiseVehicleClient)
	firstPage := mock.MatchedBy(func(in *iotfleetwise.ListVehiclesInput) bool {
		return in.NextToken == nil
	})
	secondPage := mock.MatchedBy(func(in *iotfleetwise.ListVehiclesInput) bool {
		return ptr.ToString(in.NextToken) == "IoTFleetWiseVehicle-page-2"
	})

	page1 := &iotfleetwise.ListVehiclesOutput{
		VehicleSummaries: []iotfleetwisetypes.VehicleSummary{{
			VehicleName:        ptr.String("test-name"),
			Arn:                ptr.String("test-arn"),
			ModelManifestArn:   ptr.String("test-model-manifest-arn"),
			DecoderManifestArn: ptr.String("test-decoder-manifest-arn"),
			CreationTime:       ptr.Time(now),
		}},
		NextToken: ptr.String("IoTFleetWiseVehicle-page-2"),
	}
	page2 := &iotfleetwise.ListVehiclesOutput{
		VehicleSummaries: []iotfleetwisetypes.VehicleSummary{{
			VehicleName: ptr.String("test-name-2"),
		}},
	}

	mockSvc.On("ListVehicles", mock.Anything, firstPage).Return(page1, nil).Once()
	mockSvc.On("ListVehicles", mock.Anything, secondPage).Return(page2, nil).Once()

	lister := IoTFleetWiseVehicleLister{mockSvc: mockSvc}

	resources, err := lister.List(context.TODO(), testListerOpts)
	a.Nil(err)
	a.Len(resources, 2)

	first := resources[0].(*IoTFleetWiseVehicle)
	a.Equal("test-name", *first.Name)
	a.Equal("test-arn", *first.ARN)
	a.Equal("test-model-manifest-arn", *first.ModelManifestARN)
	a.Equal("test-decoder-manifest-arn", *first.DecoderManifestARN)
	a.Equal(now, *first.CreatedAt)

	second := resources[1].(*IoTFleetWiseVehicle)
	a.Equal("test-name-2", *second.Name)
	mockSvc.AssertExpectations(t)
}

func Test_Mock_IoTFleetWiseVehicle_Remove(t *testing.T) {
	a := assert.New(t)
	now := time.Now().UTC().Truncate(time.Second)

	mockSvc := new(mockIoTFleetWiseVehicleClient)
	resource := IoTFleetWiseVehicle{
		svc:                mockSvc,
		Name:               ptr.String("test-name"),
		ARN:                ptr.String("test-arn"),
		ModelManifestARN:   ptr.String("test-model-manifest-arn"),
		DecoderManifestARN: ptr.String("test-decoder-manifest-arn"),
		CreatedAt:          ptr.Time(now),
	}

	mockSvc.On("DeleteVehicle", mock.Anything, &iotfleetwise.DeleteVehicleInput{
		VehicleName: resource.Name,
	}).Return(&iotfleetwise.DeleteVehicleOutput{}, nil)

	err := resource.Remove(context.TODO())
	a.Nil(err)
	mockSvc.AssertExpectations(t)
}

func Test_IoTFleetWiseVehicle_Properties(t *testing.T) {
	a := assert.New(t)
	now := time.Now().UTC().Truncate(time.Second)

	resource := IoTFleetWiseVehicle{
		Name:               ptr.String("test-name"),
		ARN:                ptr.String("test-arn"),
		ModelManifestARN:   ptr.String("test-model-manifest-arn"),
		DecoderManifestARN: ptr.String("test-decoder-manifest-arn"),
		CreatedAt:          ptr.Time(now),
	}

	props := resource.Properties()
	a.Equal("test-name", props.Get("Name"))
	a.Equal("test-arn", props.Get("ARN"))
	a.Equal("test-model-manifest-arn", props.Get("ModelManifestARN"))
	a.Equal("test-decoder-manifest-arn", props.Get("DecoderManifestARN"))
	a.Equal(now.Format(time.RFC3339), props.Get("CreatedAt"))

	a.Equal("test-name", resource.String())
}
