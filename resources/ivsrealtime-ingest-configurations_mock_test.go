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

func Test_Mock_IVSRealTimeIngestConfiguration_List(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockIVSRealTimeClient)

	mockSvc.On("ListIngestConfigurations", mock.Anything, mock.MatchedBy(func(in *ivsrealtime.ListIngestConfigurationsInput) bool {
		return in.NextToken == nil
	})).Return(&ivsrealtime.ListIngestConfigurationsOutput{
		IngestConfigurations: []ivsrealtimetypes.IngestConfigurationSummary{{
			Arn:            ptr.String("arn-1"),
			Name:           ptr.String("first"),
			StageArn:       ptr.String("stage-1"),
			State:          ivsrealtimetypes.IngestConfigurationStateActive,
			IngestProtocol: ivsrealtimetypes.IngestProtocolRtmps,
		}},
		NextToken: ptr.String(mockNextPageToken),
	}, nil).Once()
	mockSvc.On("ListIngestConfigurations", mock.Anything, mock.MatchedBy(func(in *ivsrealtime.ListIngestConfigurationsInput) bool {
		return in.NextToken != nil && *in.NextToken == mockNextPageToken
	})).Return(&ivsrealtime.ListIngestConfigurationsOutput{
		IngestConfigurations: []ivsrealtimetypes.IngestConfigurationSummary{{
			Arn: ptr.String("arn-2"),
		}},
	}, nil).Once()

	lister := IVSRealTimeIngestConfigurationLister{mockSvc: mockSvc}
	resources, err := lister.List(context.TODO(), testListerOpts)
	a.Nil(err)
	a.Len(resources, 2)

	first := resources[0].(*IVSRealTimeIngestConfiguration)
	second := resources[1].(*IVSRealTimeIngestConfiguration)
	a.Equal("first", first.String())
	a.Equal("RTMPS", first.IngestProtocol)
	a.Equal("arn-2", second.String())
	mockSvc.AssertExpectations(t)
}

func Test_Mock_IVSRealTimeIngestConfiguration_Remove(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockIVSRealTimeClient)

	mockSvc.On("DeleteIngestConfiguration", mock.Anything, &ivsrealtime.DeleteIngestConfigurationInput{
		Arn:   ptr.String("arn-1"),
		Force: true,
	}).Return(&ivsrealtime.DeleteIngestConfigurationOutput{}, nil).Once()

	r := IVSRealTimeIngestConfiguration{svc: mockSvc, ARN: ptr.String("arn-1")}
	a.Nil(r.Remove(context.TODO()))
	mockSvc.AssertExpectations(t)
}

func Test_IVSRealTimeIngestConfiguration_Properties(t *testing.T) {
	a := assert.New(t)

	r := IVSRealTimeIngestConfiguration{
		ARN:            ptr.String("arn-1"),
		Name:           ptr.String("first"),
		StageARN:       ptr.String("stage-1"),
		State:          "ACTIVE",
		IngestProtocol: "RTMPS",
		UserID:         ptr.String("user-1"),
	}

	props := r.Properties()
	a.Equal("arn-1", props.Get("ARN"))
	a.Equal("stage-1", props.Get("StageARN"))
	a.Equal("RTMPS", props.Get("IngestProtocol"))
	a.Equal("user-1", props.Get("UserID"))
	a.Equal("first", r.String())
}
