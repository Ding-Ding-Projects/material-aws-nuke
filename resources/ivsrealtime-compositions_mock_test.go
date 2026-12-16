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

func Test_Mock_IVSRealTimeComposition_List(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockIVSRealTimeClient)

	mockSvc.On("ListCompositions", mock.Anything, mock.MatchedBy(func(in *ivsrealtime.ListCompositionsInput) bool {
		return in.NextToken == nil
	})).Return(&ivsrealtime.ListCompositionsOutput{
		Compositions: []ivsrealtimetypes.CompositionSummary{{
			Arn:      ptr.String("arn-1"),
			StageArn: ptr.String("stage-1"),
			State:    ivsrealtimetypes.CompositionStateActive,
			Tags:     map[string]string{"Environment": "test"},
		}},
		NextToken: ptr.String(mockNextPageToken),
	}, nil).Once()
	mockSvc.On("ListCompositions", mock.Anything, mock.MatchedBy(func(in *ivsrealtime.ListCompositionsInput) bool {
		return in.NextToken != nil && *in.NextToken == mockNextPageToken
	})).Return(&ivsrealtime.ListCompositionsOutput{
		Compositions: []ivsrealtimetypes.CompositionSummary{{
			Arn:   ptr.String("arn-2"),
			State: ivsrealtimetypes.CompositionStateStopped,
		}},
	}, nil).Once()

	lister := IVSRealTimeCompositionLister{mockSvc: mockSvc}
	resources, err := lister.List(context.TODO(), testListerOpts)
	a.Nil(err)
	a.Len(resources, 2)

	first := resources[0].(*IVSRealTimeComposition)
	second := resources[1].(*IVSRealTimeComposition)
	a.Equal("stage-1", *first.StageARN)
	a.Nil(first.Filter())
	a.NotNil(second.Filter())
	mockSvc.AssertExpectations(t)
}

func Test_Mock_IVSRealTimeComposition_Remove(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockIVSRealTimeClient)

	mockSvc.On("StopComposition", mock.Anything, &ivsrealtime.StopCompositionInput{
		Arn: ptr.String("arn-1"),
	}).Return(&ivsrealtime.StopCompositionOutput{}, nil).Once()

	r := IVSRealTimeComposition{svc: mockSvc, ARN: ptr.String("arn-1")}
	a.Nil(r.Remove(context.TODO()))
	mockSvc.AssertExpectations(t)
}

func Test_IVSRealTimeComposition_Properties(t *testing.T) {
	a := assert.New(t)

	r := IVSRealTimeComposition{
		ARN:      ptr.String("arn-1"),
		StageARN: ptr.String("stage-1"),
		State:    "ACTIVE",
		Tags:     map[string]string{"Environment": "test"},
	}

	props := r.Properties()
	a.Equal("arn-1", props.Get("ARN"))
	a.Equal("stage-1", props.Get("StageARN"))
	a.Equal("ACTIVE", props.Get("State"))
	a.Equal("test", props.Get("tag:Environment"))
	a.Equal("arn-1", r.String())
}
