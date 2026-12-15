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

type mockIoTFleetWiseDecoderManifestClient struct {
	mock.Mock
}

func (m *mockIoTFleetWiseDecoderManifestClient) ListDecoderManifests(
	ctx context.Context, params *iotfleetwise.ListDecoderManifestsInput, _ ...func(*iotfleetwise.Options),
) (*iotfleetwise.ListDecoderManifestsOutput, error) {
	args := m.Called(ctx, params)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*iotfleetwise.ListDecoderManifestsOutput), args.Error(1)
}

func (m *mockIoTFleetWiseDecoderManifestClient) DeleteDecoderManifest(
	ctx context.Context, params *iotfleetwise.DeleteDecoderManifestInput, _ ...func(*iotfleetwise.Options),
) (*iotfleetwise.DeleteDecoderManifestOutput, error) {
	args := m.Called(ctx, params)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*iotfleetwise.DeleteDecoderManifestOutput), args.Error(1)
}

func Test_Mock_IoTFleetWiseDecoderManifest_List(t *testing.T) {
	a := assert.New(t)
	now := time.Now().UTC().Truncate(time.Second)

	mockSvc := new(mockIoTFleetWiseDecoderManifestClient)
	firstPage := mock.MatchedBy(func(in *iotfleetwise.ListDecoderManifestsInput) bool {
		return in.NextToken == nil
	})
	secondPage := mock.MatchedBy(func(in *iotfleetwise.ListDecoderManifestsInput) bool {
		return ptr.ToString(in.NextToken) == "IoTFleetWiseDecoderManifest-page-2"
	})

	page1 := &iotfleetwise.ListDecoderManifestsOutput{
		Summaries: []iotfleetwisetypes.DecoderManifestSummary{{
			Name:             ptr.String("test-name"),
			Arn:              ptr.String("test-arn"),
			Status:           iotfleetwisetypes.ManifestStatusActive,
			ModelManifestArn: ptr.String("test-model-manifest-arn"),
			CreationTime:     ptr.Time(now),
		}},
		NextToken: ptr.String("IoTFleetWiseDecoderManifest-page-2"),
	}
	page2 := &iotfleetwise.ListDecoderManifestsOutput{
		Summaries: []iotfleetwisetypes.DecoderManifestSummary{{
			Name: ptr.String("test-name-2"),
		}},
	}

	mockSvc.On("ListDecoderManifests", mock.Anything, firstPage).Return(page1, nil).Once()
	mockSvc.On("ListDecoderManifests", mock.Anything, secondPage).Return(page2, nil).Once()

	lister := IoTFleetWiseDecoderManifestLister{mockSvc: mockSvc}

	resources, err := lister.List(context.TODO(), testListerOpts)
	a.Nil(err)
	a.Len(resources, 2)

	first := resources[0].(*IoTFleetWiseDecoderManifest)
	a.Equal("test-name", *first.Name)
	a.Equal("test-arn", *first.ARN)
	a.Equal(string(iotfleetwisetypes.ManifestStatusActive), first.Status)
	a.Equal("test-model-manifest-arn", *first.ModelManifestARN)
	a.Equal(now, *first.CreatedAt)

	second := resources[1].(*IoTFleetWiseDecoderManifest)
	a.Equal("test-name-2", *second.Name)
	mockSvc.AssertExpectations(t)
}

func Test_Mock_IoTFleetWiseDecoderManifest_Remove(t *testing.T) {
	a := assert.New(t)
	now := time.Now().UTC().Truncate(time.Second)

	mockSvc := new(mockIoTFleetWiseDecoderManifestClient)
	resource := IoTFleetWiseDecoderManifest{
		svc:              mockSvc,
		Name:             ptr.String("test-name"),
		ARN:              ptr.String("test-arn"),
		Status:           string(iotfleetwisetypes.ManifestStatusActive),
		ModelManifestARN: ptr.String("test-model-manifest-arn"),
		CreatedAt:        ptr.Time(now),
	}

	mockSvc.On("DeleteDecoderManifest", mock.Anything, &iotfleetwise.DeleteDecoderManifestInput{
		Name: resource.Name,
	}).Return(&iotfleetwise.DeleteDecoderManifestOutput{}, nil)

	err := resource.Remove(context.TODO())
	a.Nil(err)
	mockSvc.AssertExpectations(t)
}

func Test_IoTFleetWiseDecoderManifest_Properties(t *testing.T) {
	a := assert.New(t)
	now := time.Now().UTC().Truncate(time.Second)

	resource := IoTFleetWiseDecoderManifest{
		Name:             ptr.String("test-name"),
		ARN:              ptr.String("test-arn"),
		Status:           string(iotfleetwisetypes.ManifestStatusActive),
		ModelManifestARN: ptr.String("test-model-manifest-arn"),
		CreatedAt:        ptr.Time(now),
	}

	props := resource.Properties()
	a.Equal("test-name", props.Get("Name"))
	a.Equal("test-arn", props.Get("ARN"))
	a.Equal(string(iotfleetwisetypes.ManifestStatusActive), props.Get("Status"))
	a.Equal("test-model-manifest-arn", props.Get("ModelManifestARN"))
	a.Equal(now.Format(time.RFC3339), props.Get("CreatedAt"))

	a.Equal("test-name", resource.String())
}
