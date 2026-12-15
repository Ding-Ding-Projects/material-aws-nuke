package resources

import (
	"context"
	"testing"

	"github.com/gotidy/ptr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"github.com/aws/aws-sdk-go-v2/service/devopsguru"
	devopsgurutypes "github.com/aws/aws-sdk-go-v2/service/devopsguru/types"
)

type mockDevOpsGuruNotificationChannelClient struct {
	mock.Mock
}

func (m *mockDevOpsGuruNotificationChannelClient) ListNotificationChannels(ctx context.Context,
	params *devopsguru.ListNotificationChannelsInput,
	_ ...func(*devopsguru.Options)) (*devopsguru.ListNotificationChannelsOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*devopsguru.ListNotificationChannelsOutput), args.Error(1)
}

func (m *mockDevOpsGuruNotificationChannelClient) RemoveNotificationChannel(ctx context.Context,
	params *devopsguru.RemoveNotificationChannelInput,
	_ ...func(*devopsguru.Options)) (*devopsguru.RemoveNotificationChannelOutput, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*devopsguru.RemoveNotificationChannelOutput), args.Error(1)
}

func Test_Mock_DevOpsGuruNotificationChannel_List(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockDevOpsGuruNotificationChannelClient)

	mockSvc.On("ListNotificationChannels", mock.Anything, mock.MatchedBy(func(in *devopsguru.ListNotificationChannelsInput) bool {
		return in.NextToken == nil
	})).Return(&devopsguru.ListNotificationChannelsOutput{
		Channels: []devopsgurutypes.NotificationChannel{
			{Id: ptr.String("chan-1"), Config: &devopsgurutypes.NotificationChannelConfig{
				Sns: &devopsgurutypes.SnsChannelConfig{TopicArn: ptr.String("arn:aws:sns:us-east-1:123456789012:ops")},
			}},
		},
		NextToken: ptr.String(mockNextPageToken),
	}, nil).Once()

	mockSvc.On("ListNotificationChannels", mock.Anything, mock.MatchedBy(func(in *devopsguru.ListNotificationChannelsInput) bool {
		return in.NextToken != nil && *in.NextToken == mockNextPageToken
	})).Return(&devopsguru.ListNotificationChannelsOutput{
		Channels: []devopsgurutypes.NotificationChannel{
			{Id: ptr.String("chan-2")},
		},
	}, nil).Once()

	lister := DevOpsGuruNotificationChannelLister{mockSvc: mockSvc}
	resources, err := lister.List(context.TODO(), testListerOpts)
	a.Nil(err)
	a.Len(resources, 2)
	a.Equal("arn:aws:sns:us-east-1:123456789012:ops", *resources[0].(*DevOpsGuruNotificationChannel).SnsTopicArn)
	a.Nil(resources[1].(*DevOpsGuruNotificationChannel).SnsTopicArn)
	a.Equal("chan-2", resources[1].(*DevOpsGuruNotificationChannel).String())
	mockSvc.AssertExpectations(t)
}

func Test_Mock_DevOpsGuruNotificationChannel_Remove(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockDevOpsGuruNotificationChannelClient)

	mockSvc.On("RemoveNotificationChannel", mock.Anything, &devopsguru.RemoveNotificationChannelInput{
		Id: ptr.String("chan-1"),
	}).Return(&devopsguru.RemoveNotificationChannelOutput{}, nil)

	r := DevOpsGuruNotificationChannel{svc: mockSvc, ID: ptr.String("chan-1")}
	a.Nil(r.Remove(context.TODO()))
	mockSvc.AssertExpectations(t)
}

func Test_DevOpsGuruNotificationChannel_Properties(t *testing.T) {
	a := assert.New(t)

	r := DevOpsGuruNotificationChannel{
		ID:          ptr.String("chan-1"),
		SnsTopicArn: ptr.String("arn:aws:sns:us-east-1:123456789012:ops"),
	}

	props := r.Properties()
	a.Equal("chan-1", props.Get("ID"))
	a.Equal("arn:aws:sns:us-east-1:123456789012:ops", props.Get("SnsTopicArn"))
	a.Equal("chan-1", r.String())
}
