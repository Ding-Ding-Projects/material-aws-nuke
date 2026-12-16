package resources

import (
	"context"
	"testing"

	"github.com/gotidy/ptr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"github.com/aws/aws-sdk-go-v2/service/ivs"
	ivstypes "github.com/aws/aws-sdk-go-v2/service/ivs/types"
)

const (
	testIVSChannelARN = "channel-1"
)

func Test_Mock_IVSStreamKey_List(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockIVSClient)

	mockSvc.On("ListChannels", mock.Anything, mock.MatchedBy(func(in *ivs.ListChannelsInput) bool {
		return in.NextToken == nil
	})).Return(&ivs.ListChannelsOutput{
		Channels:  []ivstypes.ChannelSummary{{Arn: ptr.String(testIVSChannelARN)}},
		NextToken: ptr.String(mockNextPageToken),
	}, nil).Once()
	mockSvc.On("ListChannels", mock.Anything, mock.MatchedBy(func(in *ivs.ListChannelsInput) bool {
		return in.NextToken != nil && *in.NextToken == mockNextPageToken
	})).Return(&ivs.ListChannelsOutput{
		Channels: []ivstypes.ChannelSummary{{Arn: ptr.String("channel-2")}},
	}, nil).Once()

	mockSvc.On("ListStreamKeys", mock.Anything, mock.MatchedBy(func(in *ivs.ListStreamKeysInput) bool {
		return *in.ChannelArn == testIVSChannelARN && in.NextToken == nil
	})).Return(&ivs.ListStreamKeysOutput{
		StreamKeys: []ivstypes.StreamKeySummary{{Arn: ptr.String("key-1"), ChannelArn: ptr.String(testIVSChannelARN)}},
		NextToken:  ptr.String("keys-2"),
	}, nil).Once()
	mockSvc.On("ListStreamKeys", mock.Anything, mock.MatchedBy(func(in *ivs.ListStreamKeysInput) bool {
		return *in.ChannelArn == testIVSChannelARN && in.NextToken != nil && *in.NextToken == "keys-2"
	})).Return(&ivs.ListStreamKeysOutput{
		StreamKeys: []ivstypes.StreamKeySummary{{Arn: ptr.String("key-2"), ChannelArn: ptr.String(testIVSChannelARN)}},
	}, nil).Once()
	mockSvc.On("ListStreamKeys", mock.Anything, mock.MatchedBy(func(in *ivs.ListStreamKeysInput) bool {
		return *in.ChannelArn == "channel-2"
	})).Return(&ivs.ListStreamKeysOutput{
		StreamKeys: []ivstypes.StreamKeySummary{{
			Arn:        ptr.String("key-3"),
			ChannelArn: ptr.String("channel-2"),
			Tags:       map[string]string{"Environment": "test"},
		}},
	}, nil).Once()

	lister := IVSStreamKeyLister{mockSvc: mockSvc}
	resources, err := lister.List(context.TODO(), testListerOpts)
	a.Nil(err)
	a.Len(resources, 3)

	last := resources[2].(*IVSStreamKey)
	a.Equal("key-3", last.String())
	a.Equal("channel-2", *last.ChannelARN)
	a.Equal("test", last.Tags["Environment"])
	mockSvc.AssertExpectations(t)
}

func Test_Mock_IVSStreamKey_Remove(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockIVSClient)

	mockSvc.On("DeleteStreamKey", mock.Anything, &ivs.DeleteStreamKeyInput{
		Arn: ptr.String("key-1"),
	}).Return(&ivs.DeleteStreamKeyOutput{}, nil).Once()

	r := IVSStreamKey{svc: mockSvc, ARN: ptr.String("key-1")}
	a.Nil(r.Remove(context.TODO()))
	mockSvc.AssertExpectations(t)
}

func Test_IVSStreamKey_Properties(t *testing.T) {
	a := assert.New(t)

	r := IVSStreamKey{
		ARN:        ptr.String("key-1"),
		ChannelARN: ptr.String(testIVSChannelARN),
		Tags:       map[string]string{"Environment": "test"},
	}

	props := r.Properties()
	a.Equal("key-1", props.Get("ARN"))
	a.Equal(testIVSChannelARN, props.Get("ChannelARN"))
	a.Equal("test", props.Get("tag:Environment"))
	a.Equal("key-1", r.String())
}
