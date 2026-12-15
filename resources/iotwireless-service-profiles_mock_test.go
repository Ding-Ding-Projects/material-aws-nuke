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

type mockIoTWirelessServiceProfileClient struct {
	mock.Mock
}

func (m *mockIoTWirelessServiceProfileClient) ListServiceProfiles(
	ctx context.Context, params *iotwireless.ListServiceProfilesInput, _ ...func(*iotwireless.Options),
) (*iotwireless.ListServiceProfilesOutput, error) {
	args := m.Called(ctx, params)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*iotwireless.ListServiceProfilesOutput), args.Error(1)
}

func (m *mockIoTWirelessServiceProfileClient) DeleteServiceProfile(
	ctx context.Context, params *iotwireless.DeleteServiceProfileInput, _ ...func(*iotwireless.Options),
) (*iotwireless.DeleteServiceProfileOutput, error) {
	args := m.Called(ctx, params)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*iotwireless.DeleteServiceProfileOutput), args.Error(1)
}

func Test_Mock_IoTWirelessServiceProfile_List(t *testing.T) {
	a := assert.New(t)

	mockSvc := new(mockIoTWirelessServiceProfileClient)
	firstPage := mock.MatchedBy(func(in *iotwireless.ListServiceProfilesInput) bool {
		return in.NextToken == nil
	})
	secondPage := mock.MatchedBy(func(in *iotwireless.ListServiceProfilesInput) bool {
		return ptr.ToString(in.NextToken) == "IoTWirelessServiceProfile-page-2"
	})

	page1 := &iotwireless.ListServiceProfilesOutput{
		ServiceProfileList: []iotwirelesstypes.ServiceProfile{{
			Id:   ptr.String("test-id"),
			Name: ptr.String("test-name"),
			Arn:  ptr.String("test-arn"),
		}},
		NextToken: ptr.String("IoTWirelessServiceProfile-page-2"),
	}
	page2 := &iotwireless.ListServiceProfilesOutput{
		ServiceProfileList: []iotwirelesstypes.ServiceProfile{{
			Id: ptr.String("test-id-2"),
		}},
	}

	mockSvc.On("ListServiceProfiles", mock.Anything, firstPage).Return(page1, nil).Once()
	mockSvc.On("ListServiceProfiles", mock.Anything, secondPage).Return(page2, nil).Once()

	lister := IoTWirelessServiceProfileLister{mockSvc: mockSvc}

	resources, err := lister.List(context.TODO(), testListerOpts)
	a.Nil(err)
	a.Len(resources, 2)

	first := resources[0].(*IoTWirelessServiceProfile)
	a.Equal("test-id", *first.ID)
	a.Equal("test-name", *first.Name)
	a.Equal("test-arn", *first.ARN)

	second := resources[1].(*IoTWirelessServiceProfile)
	a.Equal("test-id-2", *second.ID)
	mockSvc.AssertExpectations(t)
}

func Test_Mock_IoTWirelessServiceProfile_Remove(t *testing.T) {
	a := assert.New(t)

	mockSvc := new(mockIoTWirelessServiceProfileClient)
	resource := IoTWirelessServiceProfile{
		svc:  mockSvc,
		ID:   ptr.String("test-id"),
		Name: ptr.String("test-name"),
		ARN:  ptr.String("test-arn"),
	}

	mockSvc.On("DeleteServiceProfile", mock.Anything, &iotwireless.DeleteServiceProfileInput{
		Id: resource.ID,
	}).Return(&iotwireless.DeleteServiceProfileOutput{}, nil)

	err := resource.Remove(context.TODO())
	a.Nil(err)
	mockSvc.AssertExpectations(t)
}

func Test_IoTWirelessServiceProfile_Properties(t *testing.T) {
	a := assert.New(t)
	resource := IoTWirelessServiceProfile{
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
