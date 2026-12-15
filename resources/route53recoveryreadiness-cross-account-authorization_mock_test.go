package resources

import (
	"context"
	"testing"

	"github.com/gotidy/ptr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"github.com/aws/aws-sdk-go-v2/service/route53recoveryreadiness"
)

func Test_Mock_Route53RecoveryReadinessCrossAccountAuthorization_List(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockRoute53RecoveryReadinessClient)

	mockSvc.On("ListCrossAccountAuthorizations", mock.Anything,
		mock.MatchedBy(func(in *route53recoveryreadiness.ListCrossAccountAuthorizationsInput) bool {
			return in.NextToken == nil
		})).
		Return(&route53recoveryreadiness.ListCrossAccountAuthorizationsOutput{
			CrossAccountAuthorizations: []string{"arn:aws:iam::111111111111:root"},
			NextToken:                  ptr.String(mockNextPageToken),
		}, nil).Once()
	mockSvc.On("ListCrossAccountAuthorizations", mock.Anything,
		mock.MatchedBy(func(in *route53recoveryreadiness.ListCrossAccountAuthorizationsInput) bool {
			return in.NextToken != nil && *in.NextToken == mockNextPageToken
		})).
		Return(&route53recoveryreadiness.ListCrossAccountAuthorizationsOutput{
			CrossAccountAuthorizations: []string{"arn:aws:iam::222222222222:root"},
		}, nil).Once()

	lister := Route53RecoveryReadinessCrossAccountAuthorizationLister{mockSvc: mockSvc}
	resources, err := lister.List(context.TODO(), testRoute53RecoveryListerOpts)
	a.Nil(err)
	a.Len(resources, 2)
	a.Equal("arn:aws:iam::111111111111:root", resources[0].(*Route53RecoveryReadinessCrossAccountAuthorization).String())
	a.Equal("arn:aws:iam::222222222222:root", resources[1].(*Route53RecoveryReadinessCrossAccountAuthorization).String())
	mockSvc.AssertExpectations(t)
}

func Test_Mock_Route53RecoveryReadinessCrossAccountAuthorization_Remove(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockRoute53RecoveryReadinessClient)

	mockSvc.On("DeleteCrossAccountAuthorization", mock.Anything,
		&route53recoveryreadiness.DeleteCrossAccountAuthorizationInput{
			CrossAccountAuthorization: ptr.String("arn:aws:iam::111111111111:root"),
		}).Return(&route53recoveryreadiness.DeleteCrossAccountAuthorizationOutput{}, nil)

	r := Route53RecoveryReadinessCrossAccountAuthorization{svc: mockSvc,
		Authorization: ptr.String("arn:aws:iam::111111111111:root")}
	a.Nil(r.Remove(context.TODO()))
	mockSvc.AssertExpectations(t)
}

func Test_Mock_Route53RecoveryReadinessCrossAccountAuthorization_Properties(t *testing.T) {
	a := assert.New(t)

	r := Route53RecoveryReadinessCrossAccountAuthorization{Authorization: ptr.String("arn:aws:iam::111111111111:root")}

	a.Equal("arn:aws:iam::111111111111:root", r.Properties().Get("Authorization"))
	a.Equal("arn:aws:iam::111111111111:root", r.String())
}
