package resources

import (
	"context"
	"testing"

	"github.com/gotidy/ptr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"github.com/aws/aws-sdk-go-v2/service/route53recoveryreadiness"
	readinesstypes "github.com/aws/aws-sdk-go-v2/service/route53recoveryreadiness/types"
)

func Test_Mock_Route53RecoveryReadinessReadinessCheck_List(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockRoute53RecoveryReadinessClient)

	mockSvc.On("ListReadinessChecks", mock.Anything,
		mock.MatchedBy(func(in *route53recoveryreadiness.ListReadinessChecksInput) bool { return in.NextToken == nil })).
		Return(&route53recoveryreadiness.ListReadinessChecksOutput{
			ReadinessChecks: []readinesstypes.ReadinessCheckOutput{
				{ReadinessCheckArn: ptr.String("arn:one"), ReadinessCheckName: ptr.String("one"), Tags: map[string]string{"Env": "test"}},
			},
			NextToken: ptr.String(mockNextPageToken),
		}, nil).Once()
	mockSvc.On("ListReadinessChecks", mock.Anything,
		mock.MatchedBy(func(in *route53recoveryreadiness.ListReadinessChecksInput) bool {
			return in.NextToken != nil && *in.NextToken == mockNextPageToken
		})).
		Return(&route53recoveryreadiness.ListReadinessChecksOutput{
			ReadinessChecks: []readinesstypes.ReadinessCheckOutput{
				{ReadinessCheckArn: ptr.String("arn:two"), ReadinessCheckName: ptr.String("two")},
			},
		}, nil).Once()

	lister := Route53RecoveryReadinessReadinessCheckLister{mockSvc: mockSvc}
	resources, err := lister.List(context.TODO(), testRoute53RecoveryListerOpts)
	a.Nil(err)
	a.Len(resources, 2)
	a.Equal("one", resources[0].(*Route53RecoveryReadinessReadinessCheck).String())
	a.Equal("test", resources[0].(*Route53RecoveryReadinessReadinessCheck).Tags["Env"])
	a.Equal("two", resources[1].(*Route53RecoveryReadinessReadinessCheck).String())
	mockSvc.AssertExpectations(t)
}

func Test_Mock_Route53RecoveryReadinessReadinessCheck_Remove(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockRoute53RecoveryReadinessClient)

	mockSvc.On("DeleteReadinessCheck", mock.Anything, &route53recoveryreadiness.DeleteReadinessCheckInput{
		ReadinessCheckName: ptr.String("one"),
	}).Return(&route53recoveryreadiness.DeleteReadinessCheckOutput{}, nil)

	r := Route53RecoveryReadinessReadinessCheck{svc: mockSvc, ARN: ptr.String("arn:one"), Name: ptr.String("one")}
	a.Nil(r.Remove(context.TODO()))
	mockSvc.AssertExpectations(t)
}

func Test_Mock_Route53RecoveryReadinessReadinessCheck_Properties(t *testing.T) {
	a := assert.New(t)

	r := Route53RecoveryReadinessReadinessCheck{ARN: ptr.String("arn:one"), Name: ptr.String("one"),
		ResourceSet: ptr.String("set-one"),
		Tags:        map[string]string{"Env": "test"}}

	props := r.Properties()
	a.Equal("arn:one", props.Get("ARN"))
	a.Equal("one", props.Get("Name"))
	a.Equal("test", props.Get("tag:Env"))
	a.Equal("set-one", props.Get("ResourceSet"))
	a.Equal("one", r.String())
}
