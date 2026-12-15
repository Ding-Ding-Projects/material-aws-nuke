package resources

import (
	"context"
	"testing"

	"github.com/gotidy/ptr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"github.com/aws/aws-sdk-go-v2/service/iotwireless"
	iotwirelesstypes "github.com/aws/aws-sdk-go-v2/service/iotwireless/types"
)

type mockIoTWirelessNetworkAnalyzerConfigurationClient struct {
	mock.Mock
}

func (m *mockIoTWirelessNetworkAnalyzerConfigurationClient) ListNetworkAnalyzerConfigurations(
	ctx context.Context, params *iotwireless.ListNetworkAnalyzerConfigurationsInput, _ ...func(*iotwireless.Options),
) (*iotwireless.ListNetworkAnalyzerConfigurationsOutput, error) {
	args := m.Called(ctx, params)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*iotwireless.ListNetworkAnalyzerConfigurationsOutput), args.Error(1)
}

func (m *mockIoTWirelessNetworkAnalyzerConfigurationClient) DeleteNetworkAnalyzerConfiguration(
	ctx context.Context, params *iotwireless.DeleteNetworkAnalyzerConfigurationInput, _ ...func(*iotwireless.Options),
) (*iotwireless.DeleteNetworkAnalyzerConfigurationOutput, error) {
	args := m.Called(ctx, params)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*iotwireless.DeleteNetworkAnalyzerConfigurationOutput), args.Error(1)
}

func Test_Mock_IoTWirelessNetworkAnalyzerConfiguration_List(t *testing.T) {
	a := assert.New(t)

	mockSvc := new(mockIoTWirelessNetworkAnalyzerConfigurationClient)
	firstPage := mock.MatchedBy(func(in *iotwireless.ListNetworkAnalyzerConfigurationsInput) bool {
		return in.NextToken == nil
	})
	secondPage := mock.MatchedBy(func(in *iotwireless.ListNetworkAnalyzerConfigurationsInput) bool {
		return ptr.ToString(in.NextToken) == "IoTWirelessNetworkAnalyzerConfiguration-page-2"
	})

	page1 := &iotwireless.ListNetworkAnalyzerConfigurationsOutput{
		NetworkAnalyzerConfigurationList: []iotwirelesstypes.NetworkAnalyzerConfigurations{{
			Name: ptr.String("test-name"),
			Arn:  ptr.String("test-arn"),
		}},
		NextToken: ptr.String("IoTWirelessNetworkAnalyzerConfiguration-page-2"),
	}
	page2 := &iotwireless.ListNetworkAnalyzerConfigurationsOutput{
		NetworkAnalyzerConfigurationList: []iotwirelesstypes.NetworkAnalyzerConfigurations{{
			Name: ptr.String("test-name-2"),
		}},
	}

	mockSvc.On("ListNetworkAnalyzerConfigurations", mock.Anything, firstPage).Return(page1, nil).Once()
	mockSvc.On("ListNetworkAnalyzerConfigurations", mock.Anything, secondPage).Return(page2, nil).Once()

	lister := IoTWirelessNetworkAnalyzerConfigurationLister{mockSvc: mockSvc}

	resources, err := lister.List(context.TODO(), testListerOpts)
	a.Nil(err)
	a.Len(resources, 2)

	first := resources[0].(*IoTWirelessNetworkAnalyzerConfiguration)
	a.Equal("test-name", *first.Name)
	a.Equal("test-arn", *first.ARN)

	second := resources[1].(*IoTWirelessNetworkAnalyzerConfiguration)
	a.Equal("test-name-2", *second.Name)
	mockSvc.AssertExpectations(t)
}

func Test_Mock_IoTWirelessNetworkAnalyzerConfiguration_Remove(t *testing.T) {
	a := assert.New(t)

	mockSvc := new(mockIoTWirelessNetworkAnalyzerConfigurationClient)
	resource := IoTWirelessNetworkAnalyzerConfiguration{
		svc:  mockSvc,
		Name: ptr.String("test-name"),
		ARN:  ptr.String("test-arn"),
	}

	mockSvc.On("DeleteNetworkAnalyzerConfiguration", mock.Anything, &iotwireless.DeleteNetworkAnalyzerConfigurationInput{
		ConfigurationName: resource.Name,
	}).Return(&iotwireless.DeleteNetworkAnalyzerConfigurationOutput{}, nil)

	err := resource.Remove(context.TODO())
	a.Nil(err)
	mockSvc.AssertExpectations(t)
}

func Test_IoTWirelessNetworkAnalyzerConfiguration_Properties(t *testing.T) {
	a := assert.New(t)
	resource := IoTWirelessNetworkAnalyzerConfiguration{
		Name: ptr.String("test-name"),
		ARN:  ptr.String("test-arn"),
	}

	props := resource.Properties()
	a.Equal("test-name", props.Get("Name"))
	a.Equal("test-arn", props.Get("ARN"))

	a.Equal("test-name", resource.String())
}
