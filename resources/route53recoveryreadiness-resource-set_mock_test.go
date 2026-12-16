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

func Test_Mock_Route53RecoveryReadinessResourceSet_List(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockRoute53RecoveryReadinessClient)

	mockSvc.On("ListResourceSets", mock.Anything,
		mock.MatchedBy(func(in *route53recoveryreadiness.ListResourceSetsInput) bool { return in.NextToken == nil })).
		Return(&route53recoveryreadiness.ListResourceSetsOutput{
			ResourceSets: []readinesstypes.ResourceSetOutput{
				{ResourceSetArn: ptr.String("arn:one"), ResourceSetName: ptr.String("one"), Tags: map[string]string{"Env": "test"}},
			},
			NextToken: ptr.String(mockNextPageToken),
		}, nil).Once()
	mockSvc.On("ListResourceSets", mock.Anything,
		mock.MatchedBy(func(in *route53recoveryreadiness.ListResourceSetsInput) bool {
			return in.NextToken != nil && *in.NextToken == mockNextPageToken
		})).
		Return(&route53recoveryreadiness.ListResourceSetsOutput{
			ResourceSets: []readinesstypes.ResourceSetOutput{{ResourceSetArn: ptr.String("arn:two"), ResourceSetName: ptr.String("two")}},
		}, nil).Once()

	lister := Route53RecoveryReadinessResourceSetLister{mockSvc: mockSvc}
	resources, err := lister.List(context.TODO(), testRoute53RecoveryListerOpts)
	a.Nil(err)
	a.Len(resources, 2)
	a.Equal("one", resources[0].(*Route53RecoveryReadinessResourceSet).String())
	a.Equal("test", resources[0].(*Route53RecoveryReadinessResourceSet).Tags["Env"])
	a.Equal("two", resources[1].(*Route53RecoveryReadinessResourceSet).String())
	mockSvc.AssertExpectations(t)
}

func Test_Mock_Route53RecoveryReadinessResourceSet_Remove(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockRoute53RecoveryReadinessClient)

	mockSvc.On("DeleteResourceSet", mock.Anything, &route53recoveryreadiness.DeleteResourceSetInput{
		ResourceSetName: ptr.String("one"),
	}).Return(&route53recoveryreadiness.DeleteResourceSetOutput{}, nil)

	r := Route53RecoveryReadinessResourceSet{svc: mockSvc, ARN: ptr.String("arn:one"), Name: ptr.String("one")}
	a.Nil(r.Remove(context.TODO()))
	mockSvc.AssertExpectations(t)
}

func Test_Mock_Route53RecoveryReadinessResourceSet_Properties(t *testing.T) {
	a := assert.New(t)

	r := Route53RecoveryReadinessResourceSet{ARN: ptr.String("arn:one"), Name: ptr.String("one"),
		Type: ptr.String("AWS::DynamoDB::Table"),
		Tags: map[string]string{"Env": "test"}}

	props := r.Properties()
	a.Equal("arn:one", props.Get("ARN"))
	a.Equal("one", props.Get("Name"))
	a.Equal("test", props.Get("tag:Env"))
	a.Equal("AWS::DynamoDB::Table", props.Get("Type"))
	a.Equal("one", r.String())
}
