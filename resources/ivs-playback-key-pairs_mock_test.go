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

func Test_Mock_IVSPlaybackKeyPair_List(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockIVSClient)

	mockSvc.On("ListPlaybackKeyPairs", mock.Anything, mock.MatchedBy(func(in *ivs.ListPlaybackKeyPairsInput) bool {
		return in.NextToken == nil
	})).Return(&ivs.ListPlaybackKeyPairsOutput{
		KeyPairs: []ivstypes.PlaybackKeyPairSummary{{
			Arn:  ptr.String("arn-1"),
			Name: ptr.String("first"),
			Tags: map[string]string{"Environment": "test"},
		}},
		NextToken: ptr.String(mockNextPageToken),
	}, nil).Once()
	mockSvc.On("ListPlaybackKeyPairs", mock.Anything, mock.MatchedBy(func(in *ivs.ListPlaybackKeyPairsInput) bool {
		return in.NextToken != nil && *in.NextToken == mockNextPageToken
	})).Return(&ivs.ListPlaybackKeyPairsOutput{
		KeyPairs: []ivstypes.PlaybackKeyPairSummary{{
			Arn: ptr.String("arn-2"),
		}},
	}, nil).Once()

	lister := IVSPlaybackKeyPairLister{mockSvc: mockSvc}
	resources, err := lister.List(context.TODO(), testListerOpts)
	a.Nil(err)
	a.Len(resources, 2)

	first := resources[0].(*IVSPlaybackKeyPair)
	second := resources[1].(*IVSPlaybackKeyPair)
	a.Equal("first", first.String())
	a.Equal("test", first.Tags["Environment"])
	a.Equal("arn-2", second.String())
	mockSvc.AssertExpectations(t)
}

func Test_Mock_IVSPlaybackKeyPair_Remove(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockIVSClient)

	mockSvc.On("DeletePlaybackKeyPair", mock.Anything, &ivs.DeletePlaybackKeyPairInput{
		Arn: ptr.String("arn-1"),
	}).Return(&ivs.DeletePlaybackKeyPairOutput{}, nil).Once()

	r := IVSPlaybackKeyPair{svc: mockSvc, ARN: ptr.String("arn-1")}
	a.Nil(r.Remove(context.TODO()))
	mockSvc.AssertExpectations(t)
}

func Test_IVSPlaybackKeyPair_Properties(t *testing.T) {
	a := assert.New(t)

	r := IVSPlaybackKeyPair{
		ARN:  ptr.String("arn-1"),
		Name: ptr.String("first"),
		Tags: map[string]string{"Environment": "test"},
	}

	props := r.Properties()
	a.Equal("arn-1", props.Get("ARN"))
	a.Equal("first", props.Get("Name"))
	a.Equal("test", props.Get("tag:Environment"))
	a.Equal("first", r.String())
}
