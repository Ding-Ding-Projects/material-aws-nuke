package resources

import (
	"context"
	"testing"

	"github.com/gotidy/ptr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"github.com/aws/aws-sdk-go-v2/service/ivschat"
	ivschattypes "github.com/aws/aws-sdk-go-v2/service/ivschat/types"
)

// mockIVSChatClient implements the client interfaces of the Amazon IVS Chat resources.
type mockIVSChatClient struct {
	mock.Mock
}

func (m *mockIVSChatClient) ListRooms(ctx context.Context, params *ivschat.ListRoomsInput,
	_ ...func(*ivschat.Options)) (*ivschat.ListRoomsOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*ivschat.ListRoomsOutput), args.Error(1)
}

func (m *mockIVSChatClient) DeleteRoom(ctx context.Context, params *ivschat.DeleteRoomInput,
	_ ...func(*ivschat.Options)) (*ivschat.DeleteRoomOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*ivschat.DeleteRoomOutput), args.Error(1)
}

func (m *mockIVSChatClient) ListLoggingConfigurations(ctx context.Context, params *ivschat.ListLoggingConfigurationsInput,
	_ ...func(*ivschat.Options)) (*ivschat.ListLoggingConfigurationsOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*ivschat.ListLoggingConfigurationsOutput), args.Error(1)
}

func (m *mockIVSChatClient) DeleteLoggingConfiguration(ctx context.Context, params *ivschat.DeleteLoggingConfigurationInput,
	_ ...func(*ivschat.Options)) (*ivschat.DeleteLoggingConfigurationOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*ivschat.DeleteLoggingConfigurationOutput), args.Error(1)
}

func Test_Mock_IVSChatRoom_List(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockIVSChatClient)

	mockSvc.On("ListRooms", mock.Anything, mock.MatchedBy(func(in *ivschat.ListRoomsInput) bool {
		return in.NextToken == nil
	})).Return(&ivschat.ListRoomsOutput{
		Rooms: []ivschattypes.RoomSummary{{
			Arn:  ptr.String("arn-1"),
			Name: ptr.String("first"),
			Tags: map[string]string{"Environment": "test"},
			Id:   ptr.String("room-1"),
		}},
		NextToken: ptr.String(mockNextPageToken),
	}, nil).Once()
	mockSvc.On("ListRooms", mock.Anything, mock.MatchedBy(func(in *ivschat.ListRoomsInput) bool {
		return in.NextToken != nil && *in.NextToken == mockNextPageToken
	})).Return(&ivschat.ListRoomsOutput{
		Rooms: []ivschattypes.RoomSummary{{
			Arn: ptr.String("arn-2"),
		}},
	}, nil).Once()

	lister := IVSChatRoomLister{mockSvc: mockSvc}
	resources, err := lister.List(context.TODO(), testListerOpts)
	a.Nil(err)
	a.Len(resources, 2)

	first := resources[0].(*IVSChatRoom)
	second := resources[1].(*IVSChatRoom)
	a.Equal("first", first.String())
	a.Equal("test", first.Tags["Environment"])
	a.Equal("arn-2", second.String())
	mockSvc.AssertExpectations(t)
}

func Test_Mock_IVSChatRoom_Remove(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockIVSChatClient)

	mockSvc.On("DeleteRoom", mock.Anything, &ivschat.DeleteRoomInput{
		Identifier: ptr.String("arn-1"),
	}).Return(&ivschat.DeleteRoomOutput{}, nil).Once()

	r := IVSChatRoom{svc: mockSvc, ARN: ptr.String("arn-1")}
	a.Nil(r.Remove(context.TODO()))
	mockSvc.AssertExpectations(t)
}

func Test_IVSChatRoom_Properties(t *testing.T) {
	a := assert.New(t)

	r := IVSChatRoom{
		ARN:  ptr.String("arn-1"),
		Name: ptr.String("first"),
		Tags: map[string]string{"Environment": "test"},
		ID:   ptr.String("room-1"),
	}

	props := r.Properties()
	a.Equal("arn-1", props.Get("ARN"))
	a.Equal("first", props.Get("Name"))
	a.Equal("test", props.Get("tag:Environment"))
	a.Equal("room-1", props.Get("ID"))
	a.Equal("first", r.String())
}
