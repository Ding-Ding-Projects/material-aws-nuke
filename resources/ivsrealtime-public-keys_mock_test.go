package resources

import (
	"context"
	"testing"

	"github.com/gotidy/ptr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"github.com/aws/aws-sdk-go-v2/service/ivsrealtime"
	ivsrealtimetypes "github.com/aws/aws-sdk-go-v2/service/ivsrealtime/types"
)

func Test_Mock_IVSRealTimePublicKey_List(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockIVSRealTimeClient)

	mockSvc.On("ListPublicKeys", mock.Anything, mock.MatchedBy(func(in *ivsrealtime.ListPublicKeysInput) bool {
		return in.NextToken == nil
	})).Return(&ivsrealtime.ListPublicKeysOutput{
		PublicKeys: []ivsrealtimetypes.PublicKeySummary{{
			Arn:  ptr.String("arn-1"),
			Name: ptr.String("first"),
			Tags: map[string]string{"Environment": "test"},
		}},
		NextToken: ptr.String(mockNextPageToken),
	}, nil).Once()
	mockSvc.On("ListPublicKeys", mock.Anything, mock.MatchedBy(func(in *ivsrealtime.ListPublicKeysInput) bool {
		return in.NextToken != nil && *in.NextToken == mockNextPageToken
	})).Return(&ivsrealtime.ListPublicKeysOutput{
		PublicKeys: []ivsrealtimetypes.PublicKeySummary{{
			Arn: ptr.String("arn-2"),
		}},
	}, nil).Once()

	lister := IVSRealTimePublicKeyLister{mockSvc: mockSvc}
	resources, err := lister.List(context.TODO(), testListerOpts)
	a.Nil(err)
	a.Len(resources, 2)

	first := resources[0].(*IVSRealTimePublicKey)
	second := resources[1].(*IVSRealTimePublicKey)
	a.Equal("first", first.String())
	a.Equal("test", first.Tags["Environment"])
	a.Equal("arn-2", second.String())
	mockSvc.AssertExpectations(t)
}

func Test_Mock_IVSRealTimePublicKey_Remove(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockIVSRealTimeClient)

	mockSvc.On("DeletePublicKey", mock.Anything, &ivsrealtime.DeletePublicKeyInput{
		Arn: ptr.String("arn-1"),
	}).Return(&ivsrealtime.DeletePublicKeyOutput{}, nil).Once()

	r := IVSRealTimePublicKey{svc: mockSvc, ARN: ptr.String("arn-1")}
	a.Nil(r.Remove(context.TODO()))
	mockSvc.AssertExpectations(t)
}

func Test_IVSRealTimePublicKey_Properties(t *testing.T) {
	a := assert.New(t)

	r := IVSRealTimePublicKey{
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
