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

func Test_Mock_Route53RecoveryReadinessRecoveryGroup_List(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockRoute53RecoveryReadinessClient)

	mockSvc.On("ListRecoveryGroups", mock.Anything,
		mock.MatchedBy(func(in *route53recoveryreadiness.ListRecoveryGroupsInput) bool { return in.NextToken == nil })).
		Return(&route53recoveryreadiness.ListRecoveryGroupsOutput{
			RecoveryGroups: []readinesstypes.RecoveryGroupOutput{
				{RecoveryGroupArn: ptr.String("arn:one"), RecoveryGroupName: ptr.String("one"), Tags: map[string]string{"Env": "test"}},
			},
			NextToken: ptr.String(mockNextPageToken),
		}, nil).Once()
	mockSvc.On("ListRecoveryGroups", mock.Anything,
		mock.MatchedBy(func(in *route53recoveryreadiness.ListRecoveryGroupsInput) bool {
			return in.NextToken != nil && *in.NextToken == mockNextPageToken
		})).
		Return(&route53recoveryreadiness.ListRecoveryGroupsOutput{
			RecoveryGroups: []readinesstypes.RecoveryGroupOutput{{RecoveryGroupArn: ptr.String("arn:two"), RecoveryGroupName: ptr.String("two")}},
		}, nil).Once()

	lister := Route53RecoveryReadinessRecoveryGroupLister{mockSvc: mockSvc}
	resources, err := lister.List(context.TODO(), testRoute53RecoveryListerOpts)
	a.Nil(err)
	a.Len(resources, 2)
	a.Equal("one", resources[0].(*Route53RecoveryReadinessRecoveryGroup).String())
	a.Equal("test", resources[0].(*Route53RecoveryReadinessRecoveryGroup).Tags["Env"])
	a.Equal("two", resources[1].(*Route53RecoveryReadinessRecoveryGroup).String())
	mockSvc.AssertExpectations(t)
}

func Test_Mock_Route53RecoveryReadinessRecoveryGroup_Remove(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockRoute53RecoveryReadinessClient)

	mockSvc.On("DeleteRecoveryGroup", mock.Anything, &route53recoveryreadiness.DeleteRecoveryGroupInput{
		RecoveryGroupName: ptr.String("one"),
	}).Return(&route53recoveryreadiness.DeleteRecoveryGroupOutput{}, nil)

	r := Route53RecoveryReadinessRecoveryGroup{svc: mockSvc, ARN: ptr.String("arn:one"), Name: ptr.String("one")}
	a.Nil(r.Remove(context.TODO()))
	mockSvc.AssertExpectations(t)
}

func Test_Mock_Route53RecoveryReadinessRecoveryGroup_Properties(t *testing.T) {
	a := assert.New(t)

	r := Route53RecoveryReadinessRecoveryGroup{ARN: ptr.String("arn:one"), Name: ptr.String("one"),
		Tags: map[string]string{"Env": "test"}}

	props := r.Properties()
	a.Equal("arn:one", props.Get("ARN"))
	a.Equal("one", props.Get("Name"))
	a.Equal("test", props.Get("tag:Env"))
	a.Equal("one", r.String())
}
