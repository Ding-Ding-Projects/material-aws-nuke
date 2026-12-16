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

func Test_Mock_IVSRealTimeEncoderConfiguration_List(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockIVSRealTimeClient)

	mockSvc.On("ListEncoderConfigurations", mock.Anything, mock.MatchedBy(func(in *ivsrealtime.ListEncoderConfigurationsInput) bool {
		return in.NextToken == nil
	})).Return(&ivsrealtime.ListEncoderConfigurationsOutput{
		EncoderConfigurations: []ivsrealtimetypes.EncoderConfigurationSummary{{
			Arn:  ptr.String("arn-1"),
			Name: ptr.String("first"),
			Tags: map[string]string{"Environment": "test"},
		}},
		NextToken: ptr.String(mockNextPageToken),
	}, nil).Once()
	mockSvc.On("ListEncoderConfigurations", mock.Anything, mock.MatchedBy(func(in *ivsrealtime.ListEncoderConfigurationsInput) bool {
		return in.NextToken != nil && *in.NextToken == mockNextPageToken
	})).Return(&ivsrealtime.ListEncoderConfigurationsOutput{
		EncoderConfigurations: []ivsrealtimetypes.EncoderConfigurationSummary{{
			Arn: ptr.String("arn-2"),
		}},
	}, nil).Once()

	lister := IVSRealTimeEncoderConfigurationLister{mockSvc: mockSvc}
	resources, err := lister.List(context.TODO(), testListerOpts)
	a.Nil(err)
	a.Len(resources, 2)

	first := resources[0].(*IVSRealTimeEncoderConfiguration)
	second := resources[1].(*IVSRealTimeEncoderConfiguration)
	a.Equal("first", first.String())
	a.Equal("test", first.Tags["Environment"])
	a.Equal("arn-2", second.String())
	mockSvc.AssertExpectations(t)
}

func Test_Mock_IVSRealTimeEncoderConfiguration_Remove(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockIVSRealTimeClient)

	mockSvc.On("DeleteEncoderConfiguration", mock.Anything, &ivsrealtime.DeleteEncoderConfigurationInput{
		Arn: ptr.String("arn-1"),
	}).Return(&ivsrealtime.DeleteEncoderConfigurationOutput{}, nil).Once()

	r := IVSRealTimeEncoderConfiguration{svc: mockSvc, ARN: ptr.String("arn-1")}
	a.Nil(r.Remove(context.TODO()))
	mockSvc.AssertExpectations(t)
}

func Test_IVSRealTimeEncoderConfiguration_Properties(t *testing.T) {
	a := assert.New(t)

	r := IVSRealTimeEncoderConfiguration{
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
