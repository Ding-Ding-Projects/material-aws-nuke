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

func Test_Mock_IVSRecordingConfiguration_List(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockIVSClient)

	mockSvc.On("ListRecordingConfigurations", mock.Anything, mock.MatchedBy(func(in *ivs.ListRecordingConfigurationsInput) bool {
		return in.NextToken == nil
	})).Return(&ivs.ListRecordingConfigurationsOutput{
		RecordingConfigurations: []ivstypes.RecordingConfigurationSummary{{
			Arn:   ptr.String("arn-1"),
			Name:  ptr.String("first"),
			Tags:  map[string]string{"Environment": "test"},
			State: ivstypes.RecordingConfigurationStateActive,
		}},
		NextToken: ptr.String(mockNextPageToken),
	}, nil).Once()
	mockSvc.On("ListRecordingConfigurations", mock.Anything, mock.MatchedBy(func(in *ivs.ListRecordingConfigurationsInput) bool {
		return in.NextToken != nil && *in.NextToken == mockNextPageToken
	})).Return(&ivs.ListRecordingConfigurationsOutput{
		RecordingConfigurations: []ivstypes.RecordingConfigurationSummary{{
			Arn: ptr.String("arn-2"),
		}},
	}, nil).Once()

	lister := IVSRecordingConfigurationLister{mockSvc: mockSvc}
	resources, err := lister.List(context.TODO(), testListerOpts)
	a.Nil(err)
	a.Len(resources, 2)

	first := resources[0].(*IVSRecordingConfiguration)
	second := resources[1].(*IVSRecordingConfiguration)
	a.Equal("first", first.String())
	a.Equal("test", first.Tags["Environment"])
	a.Equal("arn-2", second.String())
	mockSvc.AssertExpectations(t)
}

func Test_Mock_IVSRecordingConfiguration_Remove(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockIVSClient)

	mockSvc.On("DeleteRecordingConfiguration", mock.Anything, &ivs.DeleteRecordingConfigurationInput{
		Arn: ptr.String("arn-1"),
	}).Return(&ivs.DeleteRecordingConfigurationOutput{}, nil).Once()

	r := IVSRecordingConfiguration{svc: mockSvc, ARN: ptr.String("arn-1")}
	a.Nil(r.Remove(context.TODO()))
	mockSvc.AssertExpectations(t)
}

func Test_IVSRecordingConfiguration_Properties(t *testing.T) {
	a := assert.New(t)

	r := IVSRecordingConfiguration{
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
