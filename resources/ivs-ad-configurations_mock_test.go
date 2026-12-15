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

func Test_Mock_IVSAdConfiguration_List(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockIVSClient)

	mockSvc.On("ListAdConfigurations", mock.Anything, mock.MatchedBy(func(in *ivs.ListAdConfigurationsInput) bool {
		return in.NextToken == nil
	})).Return(&ivs.ListAdConfigurationsOutput{
		AdConfigurations: []ivstypes.AdConfigurationSummary{{
			Arn:  ptr.String("arn-1"),
			Name: ptr.String("first"),
			Tags: map[string]string{"Environment": "test"},
		}},
		NextToken: ptr.String(mockNextPageToken),
	}, nil).Once()
	mockSvc.On("ListAdConfigurations", mock.Anything, mock.MatchedBy(func(in *ivs.ListAdConfigurationsInput) bool {
		return in.NextToken != nil && *in.NextToken == mockNextPageToken
	})).Return(&ivs.ListAdConfigurationsOutput{
		AdConfigurations: []ivstypes.AdConfigurationSummary{{
			Arn: ptr.String("arn-2"),
		}},
	}, nil).Once()

	lister := IVSAdConfigurationLister{mockSvc: mockSvc}
	resources, err := lister.List(context.TODO(), testListerOpts)
	a.Nil(err)
	a.Len(resources, 2)

	first := resources[0].(*IVSAdConfiguration)
	second := resources[1].(*IVSAdConfiguration)
	a.Equal("first", first.String())
	a.Equal("test", first.Tags["Environment"])
	a.Equal("arn-2", second.String())
	mockSvc.AssertExpectations(t)
}

func Test_Mock_IVSAdConfiguration_Remove(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockIVSClient)

	mockSvc.On("DeleteAdConfiguration", mock.Anything, &ivs.DeleteAdConfigurationInput{
		Arn: ptr.String("arn-1"),
	}).Return(&ivs.DeleteAdConfigurationOutput{}, nil).Once()

	r := IVSAdConfiguration{svc: mockSvc, ARN: ptr.String("arn-1")}
	a.Nil(r.Remove(context.TODO()))
	mockSvc.AssertExpectations(t)
}

func Test_IVSAdConfiguration_Properties(t *testing.T) {
	a := assert.New(t)

	r := IVSAdConfiguration{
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
