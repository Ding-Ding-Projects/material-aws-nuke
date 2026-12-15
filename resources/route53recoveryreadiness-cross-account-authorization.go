package resources

import (
	"context"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/route53recoveryreadiness"

	"github.com/ekristen/libnuke/pkg/registry"
	"github.com/ekristen/libnuke/pkg/resource"
	"github.com/ekristen/libnuke/pkg/types"

	"github.com/ekristen/aws-nuke/v3/pkg/nuke"
)

const Route53RecoveryReadinessCrossAccountAuthorizationResource = "Route53RecoveryReadinessCrossAccountAuthorization"

func init() {
	registry.Register(&registry.Registration{
		Name:     Route53RecoveryReadinessCrossAccountAuthorizationResource,
		Scope:    nuke.Account,
		Resource: &Route53RecoveryReadinessCrossAccountAuthorization{},
		Lister:   &Route53RecoveryReadinessCrossAccountAuthorizationLister{},
	})
}

type Route53RecoveryReadinessCrossAccountAuthorizationLister struct {
	mockSvc Route53RecoveryReadinessClient
}

func (l *Route53RecoveryReadinessCrossAccountAuthorizationLister) List(
	ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)
	var resources []resource.Resource

	if !route53RecoveryInHomeRegion(opts) {
		return resources, nil
	}

	svc := newRoute53RecoveryReadinessClient(l.mockSvc, opts)

	paginator := route53recoveryreadiness.NewListCrossAccountAuthorizationsPaginator(svc,
		&route53recoveryreadiness.ListCrossAccountAuthorizationsInput{MaxResults: aws.Int32(100)})

	for paginator.HasMorePages() {
		resp, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for _, authorization := range resp.CrossAccountAuthorizations {
			resources = append(resources, &Route53RecoveryReadinessCrossAccountAuthorization{
				svc:           svc,
				Authorization: aws.String(authorization),
			})
		}
	}

	return resources, nil
}

// Route53RecoveryReadinessCrossAccountAuthorization is an IAM principal from another account that
// has been allowed to create readiness checks for resources in this account.
type Route53RecoveryReadinessCrossAccountAuthorization struct {
	svc           Route53RecoveryReadinessClient
	Authorization *string
}

func (r *Route53RecoveryReadinessCrossAccountAuthorization) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteCrossAccountAuthorization(ctx,
		&route53recoveryreadiness.DeleteCrossAccountAuthorizationInput{
			CrossAccountAuthorization: r.Authorization,
		})
	return err
}

func (r *Route53RecoveryReadinessCrossAccountAuthorization) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *Route53RecoveryReadinessCrossAccountAuthorization) String() string {
	return *r.Authorization
}
