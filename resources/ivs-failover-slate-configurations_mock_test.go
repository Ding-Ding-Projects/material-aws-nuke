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

func Test_Mock_IVSFailoverSlateConfiguration_List(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockIVSClient)

	mockSvc.On("ListFailoverSlateConfigurations", mock.Anything, mock.MatchedBy(func(in *ivs.ListFailoverSlateConfigurationsInput) bool {
		return in.NextToken == nil
	})).Return(&ivs.ListFailoverSlateConfigurationsOutput{
		FailoverSlateConfigurations: []ivstypes.FailoverSlateConfigurationSummary{{
			Arn:   ptr.String("arn-1"),
			Name:  ptr.String("first"),
			Tags:  map[string]string{"Environment": "test"},
			State: ivstypes.FailoverSlateConfigurationState("ACTIVE"),
		}},
		NextToken: ptr.String(mockNextPageToken),
	}, nil).Once()
	mockSvc.On("ListFailoverSlateConfigurations", mock.Anything, mock.MatchedBy(func(in *ivs.ListFailoverSlateConfigurationsInput) bool {
		return in.NextToken != nil && *in.NextToken == mockNextPageToken
	})).Return(&ivs.ListFailoverSlateConfigurationsOutput{
		FailoverSlateConfigurations: []ivstypes.FailoverSlateConfigurationSummary{{
			Arn: ptr.String("arn-2"),
		}},
	}, nil).Once()

	lister := IVSFailoverSlateConfigurationLister{mockSvc: mockSvc}
	resources, err := lister.List(context.TODO(), testListerOpts)
	a.Nil(err)
	a.Len(resources, 2)

	first := resources[0].(*IVSFailoverSlateConfiguration)
	second := resources[1].(*IVSFailoverSlateConfiguration)
	a.Equal("first", first.String())
	a.Equal("test", first.Tags["Environment"])
	a.Equal("arn-2", second.String())
	mockSvc.AssertExpectations(t)
}

func Test_Mock_IVSFailoverSlateConfiguration_Remove(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockIVSClient)

	mockSvc.On("DeleteFailoverSlateConfiguration", mock.Anything, &ivs.DeleteFailoverSlateConfigurationInput{
		Arn: ptr.String("arn-1"),
	}).Return(&ivs.DeleteFailoverSlateConfigurationOutput{}, nil).Once()

	r := IVSFailoverSlateConfiguration{svc: mockSvc, ARN: ptr.String("arn-1")}
	a.Nil(r.Remove(context.TODO()))
	mockSvc.AssertExpectations(t)
}

func Test_IVSFailoverSlateConfiguration_Properties(t *testing.T) {
	a := assert.New(t)

	r := IVSFailoverSlateConfiguration{
		ARN:   ptr.String("arn-1"),
		Name:  ptr.String("first"),
		Tags:  map[string]string{"Environment": "test"},
		State: "ACTIVE",
	}

	props := r.Properties()
	a.Equal("arn-1", props.Get("ARN"))
	a.Equal("first", props.Get("Name"))
	a.Equal("test", props.Get("tag:Environment"))
	a.Equal("ACTIVE", props.Get("State"))
	a.Equal("first", r.String())
}
