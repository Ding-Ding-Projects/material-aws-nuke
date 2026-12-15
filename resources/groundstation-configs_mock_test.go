package resources

import (
	"context"
	"testing"

	"github.com/gotidy/ptr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"github.com/aws/aws-sdk-go-v2/service/groundstation"
	groundstationtypes "github.com/aws/aws-sdk-go-v2/service/groundstation/types"
)

type mockGroundStationConfigClient struct {
	mock.Mock
}

func (m *mockGroundStationConfigClient) ListConfigs(
	ctx context.Context, params *groundstation.ListConfigsInput, _ ...func(*groundstation.Options),
) (*groundstation.ListConfigsOutput, error) {
	args := m.Called(ctx, params)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*groundstation.ListConfigsOutput), args.Error(1)
}

func (m *mockGroundStationConfigClient) DeleteConfig(
	ctx context.Context, params *groundstation.DeleteConfigInput, _ ...func(*groundstation.Options),
) (*groundstation.DeleteConfigOutput, error) {
	args := m.Called(ctx, params)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*groundstation.DeleteConfigOutput), args.Error(1)
}

func Test_Mock_GroundStationConfig_List(t *testing.T) {
	a := assert.New(t)

	mockSvc := new(mockGroundStationConfigClient)
	firstPage := mock.MatchedBy(func(in *groundstation.ListConfigsInput) bool {
		return in.NextToken == nil
	})
	secondPage := mock.MatchedBy(func(in *groundstation.ListConfigsInput) bool {
		return ptr.ToString(in.NextToken) == "GroundStationConfig-page-2"
	})

	page1 := &groundstation.ListConfigsOutput{
		ConfigList: []groundstationtypes.ConfigListItem{{
			ConfigId:   ptr.String("test-id"),
			Name:       ptr.String("test-name"),
			ConfigArn:  ptr.String("test-arn"),
			ConfigType: groundstationtypes.ConfigCapabilityTypeTracking,
		}},
		NextToken: ptr.String("GroundStationConfig-page-2"),
	}
	page2 := &groundstation.ListConfigsOutput{
		ConfigList: []groundstationtypes.ConfigListItem{{
			ConfigId: ptr.String("test-id-2"),
		}},
	}

	mockSvc.On("ListConfigs", mock.Anything, firstPage).Return(page1, nil).Once()
	mockSvc.On("ListConfigs", mock.Anything, secondPage).Return(page2, nil).Once()

	lister := GroundStationConfigLister{mockSvc: mockSvc}

	resources, err := lister.List(context.TODO(), testListerOpts)
	a.Nil(err)
	a.Len(resources, 2)

	first := resources[0].(*GroundStationConfig)
	a.Equal("test-id", *first.ID)
	a.Equal("test-name", *first.Name)
	a.Equal("test-arn", *first.ARN)
	a.Equal(string(groundstationtypes.ConfigCapabilityTypeTracking), first.Type)

	second := resources[1].(*GroundStationConfig)
	a.Equal("test-id-2", *second.ID)
	mockSvc.AssertExpectations(t)
}

func Test_Mock_GroundStationConfig_Remove(t *testing.T) {
	a := assert.New(t)

	mockSvc := new(mockGroundStationConfigClient)
	resource := GroundStationConfig{
		svc:  mockSvc,
		ID:   ptr.String("test-id"),
		Name: ptr.String("test-name"),
		ARN:  ptr.String("test-arn"),
		Type: string(groundstationtypes.ConfigCapabilityTypeTracking),
	}

	mockSvc.On("DeleteConfig", mock.Anything, &groundstation.DeleteConfigInput{
		ConfigId:   resource.ID,
		ConfigType: groundstationtypes.ConfigCapabilityType(resource.Type),
	}).Return(&groundstation.DeleteConfigOutput{}, nil)

	err := resource.Remove(context.TODO())
	a.Nil(err)
	mockSvc.AssertExpectations(t)
}

func Test_GroundStationConfig_Properties(t *testing.T) {
	a := assert.New(t)
	resource := GroundStationConfig{
		ID:   ptr.String("test-id"),
		Name: ptr.String("test-name"),
		ARN:  ptr.String("test-arn"),
		Type: string(groundstationtypes.ConfigCapabilityTypeTracking),
	}

	props := resource.Properties()
	a.Equal("test-id", props.Get("ID"))
	a.Equal("test-name", props.Get("Name"))
	a.Equal("test-arn", props.Get("ARN"))
	a.Equal(string(groundstationtypes.ConfigCapabilityTypeTracking), props.Get("Type"))

	a.Equal("test-name", resource.String())
}
