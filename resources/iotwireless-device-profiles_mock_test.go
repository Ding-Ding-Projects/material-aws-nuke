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

type mockIoTWirelessDeviceProfileClient struct {
	mock.Mock
}

func (m *mockIoTWirelessDeviceProfileClient) ListDeviceProfiles(
	ctx context.Context, params *iotwireless.ListDeviceProfilesInput, _ ...func(*iotwireless.Options),
) (*iotwireless.ListDeviceProfilesOutput, error) {
	args := m.Called(ctx, params)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*iotwireless.ListDeviceProfilesOutput), args.Error(1)
}

func (m *mockIoTWirelessDeviceProfileClient) DeleteDeviceProfile(
	ctx context.Context, params *iotwireless.DeleteDeviceProfileInput, _ ...func(*iotwireless.Options),
) (*iotwireless.DeleteDeviceProfileOutput, error) {
	args := m.Called(ctx, params)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*iotwireless.DeleteDeviceProfileOutput), args.Error(1)
}

func Test_Mock_IoTWirelessDeviceProfile_List(t *testing.T) {
	a := assert.New(t)

	mockSvc := new(mockIoTWirelessDeviceProfileClient)
	firstPage := mock.MatchedBy(func(in *iotwireless.ListDeviceProfilesInput) bool {
		return in.NextToken == nil
	})
	secondPage := mock.MatchedBy(func(in *iotwireless.ListDeviceProfilesInput) bool {
		return ptr.ToString(in.NextToken) == "IoTWirelessDeviceProfile-page-2"
	})

	page1 := &iotwireless.ListDeviceProfilesOutput{
		DeviceProfileList: []iotwirelesstypes.DeviceProfile{{
			Id:   ptr.String("test-id"),
			Name: ptr.String("test-name"),
			Arn:  ptr.String("test-arn"),
		}},
		NextToken: ptr.String("IoTWirelessDeviceProfile-page-2"),
	}
	page2 := &iotwireless.ListDeviceProfilesOutput{
		DeviceProfileList: []iotwirelesstypes.DeviceProfile{{
			Id: ptr.String("test-id-2"),
		}},
	}

	mockSvc.On("ListDeviceProfiles", mock.Anything, firstPage).Return(page1, nil).Once()
	mockSvc.On("ListDeviceProfiles", mock.Anything, secondPage).Return(page2, nil).Once()

	lister := IoTWirelessDeviceProfileLister{mockSvc: mockSvc}

	resources, err := lister.List(context.TODO(), testListerOpts)
	a.Nil(err)
	a.Len(resources, 2)

	first := resources[0].(*IoTWirelessDeviceProfile)
	a.Equal("test-id", *first.ID)
	a.Equal("test-name", *first.Name)
	a.Equal("test-arn", *first.ARN)

	second := resources[1].(*IoTWirelessDeviceProfile)
	a.Equal("test-id-2", *second.ID)
	mockSvc.AssertExpectations(t)
}

func Test_Mock_IoTWirelessDeviceProfile_Remove(t *testing.T) {
	a := assert.New(t)

	mockSvc := new(mockIoTWirelessDeviceProfileClient)
	resource := IoTWirelessDeviceProfile{
		svc:  mockSvc,
		ID:   ptr.String("test-id"),
		Name: ptr.String("test-name"),
		ARN:  ptr.String("test-arn"),
	}

	mockSvc.On("DeleteDeviceProfile", mock.Anything, &iotwireless.DeleteDeviceProfileInput{
		Id: resource.ID,
	}).Return(&iotwireless.DeleteDeviceProfileOutput{}, nil)

	err := resource.Remove(context.TODO())
	a.Nil(err)
	mockSvc.AssertExpectations(t)
}

func Test_IoTWirelessDeviceProfile_Properties(t *testing.T) {
	a := assert.New(t)
	resource := IoTWirelessDeviceProfile{
		ID:   ptr.String("test-id"),
		Name: ptr.String("test-name"),
		ARN:  ptr.String("test-arn"),
	}

	props := resource.Properties()
	a.Equal("test-id", props.Get("ID"))
	a.Equal("test-name", props.Get("Name"))
	a.Equal("test-arn", props.Get("ARN"))

	a.Equal("test-name", resource.String())
}
