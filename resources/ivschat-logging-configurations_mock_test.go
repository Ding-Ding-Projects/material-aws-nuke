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

func Test_Mock_IVSChatLoggingConfiguration_List(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockIVSChatClient)

	mockSvc.On("ListLoggingConfigurations", mock.Anything, mock.MatchedBy(func(in *ivschat.ListLoggingConfigurationsInput) bool {
		return in.NextToken == nil
	})).Return(&ivschat.ListLoggingConfigurationsOutput{
		LoggingConfigurations: []ivschattypes.LoggingConfigurationSummary{{
			Arn:   ptr.String("arn-1"),
			Name:  ptr.String("first"),
			Tags:  map[string]string{"Environment": "test"},
			State: ivschattypes.LoggingConfigurationStateActive,
		}},
		NextToken: ptr.String(mockNextPageToken),
	}, nil).Once()
	mockSvc.On("ListLoggingConfigurations", mock.Anything, mock.MatchedBy(func(in *ivschat.ListLoggingConfigurationsInput) bool {
		return in.NextToken != nil && *in.NextToken == mockNextPageToken
	})).Return(&ivschat.ListLoggingConfigurationsOutput{
		LoggingConfigurations: []ivschattypes.LoggingConfigurationSummary{{
			Arn: ptr.String("arn-2"),
		}},
	}, nil).Once()

	lister := IVSChatLoggingConfigurationLister{mockSvc: mockSvc}
	resources, err := lister.List(context.TODO(), testListerOpts)
	a.Nil(err)
	a.Len(resources, 2)

	first := resources[0].(*IVSChatLoggingConfiguration)
	second := resources[1].(*IVSChatLoggingConfiguration)
	a.Equal("first", first.String())
	a.Equal("test", first.Tags["Environment"])
	a.Equal("arn-2", second.String())
	mockSvc.AssertExpectations(t)
}

func Test_Mock_IVSChatLoggingConfiguration_Remove(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockIVSChatClient)

	mockSvc.On("DeleteLoggingConfiguration", mock.Anything, &ivschat.DeleteLoggingConfigurationInput{
		Identifier: ptr.String("arn-1"),
	}).Return(&ivschat.DeleteLoggingConfigurationOutput{}, nil).Once()

	r := IVSChatLoggingConfiguration{svc: mockSvc, ARN: ptr.String("arn-1")}
	a.Nil(r.Remove(context.TODO()))
	mockSvc.AssertExpectations(t)
}

func Test_IVSChatLoggingConfiguration_Properties(t *testing.T) {
	a := assert.New(t)

	r := IVSChatLoggingConfiguration{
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

func Test_IVSChatLoggingConfiguration_Filter(t *testing.T) {
	a := assert.New(t)

	r := IVSChatLoggingConfiguration{ARN: ptr.String("arn-1"), State: string(ivschattypes.LoggingConfigurationStateDeleting)}
	a.NotNil(r.Filter())

	r.State = string(ivschattypes.LoggingConfigurationStateActive)
	a.Nil(r.Filter())
}
