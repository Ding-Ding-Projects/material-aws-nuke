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

func Test_Mock_IVSPlaybackRestrictionPolicy_List(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockIVSClient)

	mockSvc.On("ListPlaybackRestrictionPolicies", mock.Anything, mock.MatchedBy(func(in *ivs.ListPlaybackRestrictionPoliciesInput) bool {
		return in.NextToken == nil
	})).Return(&ivs.ListPlaybackRestrictionPoliciesOutput{
		PlaybackRestrictionPolicies: []ivstypes.PlaybackRestrictionPolicySummary{{
			Arn:  ptr.String("arn-1"),
			Name: ptr.String("first"),
			Tags: map[string]string{"Environment": "test"},
		}},
		NextToken: ptr.String(mockNextPageToken),
	}, nil).Once()
	mockSvc.On("ListPlaybackRestrictionPolicies", mock.Anything, mock.MatchedBy(func(in *ivs.ListPlaybackRestrictionPoliciesInput) bool {
		return in.NextToken != nil && *in.NextToken == mockNextPageToken
	})).Return(&ivs.ListPlaybackRestrictionPoliciesOutput{
		PlaybackRestrictionPolicies: []ivstypes.PlaybackRestrictionPolicySummary{{
			Arn: ptr.String("arn-2"),
		}},
	}, nil).Once()

	lister := IVSPlaybackRestrictionPolicyLister{mockSvc: mockSvc}
	resources, err := lister.List(context.TODO(), testListerOpts)
	a.Nil(err)
	a.Len(resources, 2)

	first := resources[0].(*IVSPlaybackRestrictionPolicy)
	second := resources[1].(*IVSPlaybackRestrictionPolicy)
	a.Equal("first", first.String())
	a.Equal("test", first.Tags["Environment"])
	a.Equal("arn-2", second.String())
	mockSvc.AssertExpectations(t)
}

func Test_Mock_IVSPlaybackRestrictionPolicy_Remove(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockIVSClient)

	mockSvc.On("DeletePlaybackRestrictionPolicy", mock.Anything, &ivs.DeletePlaybackRestrictionPolicyInput{
		Arn: ptr.String("arn-1"),
	}).Return(&ivs.DeletePlaybackRestrictionPolicyOutput{}, nil).Once()

	r := IVSPlaybackRestrictionPolicy{svc: mockSvc, ARN: ptr.String("arn-1")}
	a.Nil(r.Remove(context.TODO()))
	mockSvc.AssertExpectations(t)
}

func Test_IVSPlaybackRestrictionPolicy_Properties(t *testing.T) {
	a := assert.New(t)

	r := IVSPlaybackRestrictionPolicy{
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
