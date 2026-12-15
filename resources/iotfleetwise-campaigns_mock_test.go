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

type mockIoTFleetWiseCampaignClient struct {
	mock.Mock
}

func (m *mockIoTFleetWiseCampaignClient) ListCampaigns(
	ctx context.Context, params *iotfleetwise.ListCampaignsInput, _ ...func(*iotfleetwise.Options),
) (*iotfleetwise.ListCampaignsOutput, error) {
	args := m.Called(ctx, params)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*iotfleetwise.ListCampaignsOutput), args.Error(1)
}

func (m *mockIoTFleetWiseCampaignClient) DeleteCampaign(
	ctx context.Context, params *iotfleetwise.DeleteCampaignInput, _ ...func(*iotfleetwise.Options),
) (*iotfleetwise.DeleteCampaignOutput, error) {
	args := m.Called(ctx, params)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*iotfleetwise.DeleteCampaignOutput), args.Error(1)
}

func Test_Mock_IoTFleetWiseCampaign_List(t *testing.T) {
	a := assert.New(t)
	now := time.Now().UTC().Truncate(time.Second)

	mockSvc := new(mockIoTFleetWiseCampaignClient)
	firstPage := mock.MatchedBy(func(in *iotfleetwise.ListCampaignsInput) bool {
		return in.NextToken == nil
	})
	secondPage := mock.MatchedBy(func(in *iotfleetwise.ListCampaignsInput) bool {
		return ptr.ToString(in.NextToken) == "IoTFleetWiseCampaign-page-2"
	})

	page1 := &iotfleetwise.ListCampaignsOutput{
		CampaignSummaries: []iotfleetwisetypes.CampaignSummary{{
			Name:             ptr.String("test-name"),
			Arn:              ptr.String("test-arn"),
			Status:           iotfleetwisetypes.CampaignStatusRunning,
			TargetArn:        ptr.String("test-target-arn"),
			SignalCatalogArn: ptr.String("test-signal-catalog-arn"),
			CreationTime:     ptr.Time(now),
		}},
		NextToken: ptr.String("IoTFleetWiseCampaign-page-2"),
	}
	page2 := &iotfleetwise.ListCampaignsOutput{
		CampaignSummaries: []iotfleetwisetypes.CampaignSummary{{
			Name: ptr.String("test-name-2"),
		}},
	}

	mockSvc.On("ListCampaigns", mock.Anything, firstPage).Return(page1, nil).Once()
	mockSvc.On("ListCampaigns", mock.Anything, secondPage).Return(page2, nil).Once()

	lister := IoTFleetWiseCampaignLister{mockSvc: mockSvc}

	resources, err := lister.List(context.TODO(), testListerOpts)
	a.Nil(err)
	a.Len(resources, 2)

	first := resources[0].(*IoTFleetWiseCampaign)
	a.Equal("test-name", *first.Name)
	a.Equal("test-arn", *first.ARN)
	a.Equal(string(iotfleetwisetypes.CampaignStatusRunning), first.Status)
	a.Equal("test-target-arn", *first.TargetARN)
	a.Equal("test-signal-catalog-arn", *first.SignalCatalogARN)
	a.Equal(now, *first.CreatedAt)

	second := resources[1].(*IoTFleetWiseCampaign)
	a.Equal("test-name-2", *second.Name)
	mockSvc.AssertExpectations(t)
}

func Test_Mock_IoTFleetWiseCampaign_Remove(t *testing.T) {
	a := assert.New(t)
	now := time.Now().UTC().Truncate(time.Second)

	mockSvc := new(mockIoTFleetWiseCampaignClient)
	resource := IoTFleetWiseCampaign{
		svc:              mockSvc,
		Name:             ptr.String("test-name"),
		ARN:              ptr.String("test-arn"),
		Status:           string(iotfleetwisetypes.CampaignStatusRunning),
		TargetARN:        ptr.String("test-target-arn"),
		SignalCatalogARN: ptr.String("test-signal-catalog-arn"),
		CreatedAt:        ptr.Time(now),
	}

	mockSvc.On("DeleteCampaign", mock.Anything, &iotfleetwise.DeleteCampaignInput{
		Name: resource.Name,
	}).Return(&iotfleetwise.DeleteCampaignOutput{}, nil)

	err := resource.Remove(context.TODO())
	a.Nil(err)
	mockSvc.AssertExpectations(t)
}

func Test_IoTFleetWiseCampaign_Properties(t *testing.T) {
	a := assert.New(t)
	now := time.Now().UTC().Truncate(time.Second)

	resource := IoTFleetWiseCampaign{
		Name:             ptr.String("test-name"),
		ARN:              ptr.String("test-arn"),
		Status:           string(iotfleetwisetypes.CampaignStatusRunning),
		TargetARN:        ptr.String("test-target-arn"),
		SignalCatalogARN: ptr.String("test-signal-catalog-arn"),
		CreatedAt:        ptr.Time(now),
	}

	props := resource.Properties()
	a.Equal("test-name", props.Get("Name"))
	a.Equal("test-arn", props.Get("ARN"))
	a.Equal(string(iotfleetwisetypes.CampaignStatusRunning), props.Get("Status"))
	a.Equal("test-target-arn", props.Get("TargetARN"))
	a.Equal("test-signal-catalog-arn", props.Get("SignalCatalogARN"))
	a.Equal(now.Format(time.RFC3339), props.Get("CreatedAt"))

	a.Equal("test-name", resource.String())
}
