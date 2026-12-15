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

const Route53RecoveryReadinessRecoveryGroupResource = "Route53RecoveryReadinessRecoveryGroup"

func init() {
	registry.Register(&registry.Registration{
		Name:     Route53RecoveryReadinessRecoveryGroupResource,
		Scope:    nuke.Account,
		Resource: &Route53RecoveryReadinessRecoveryGroup{},
		Lister:   &Route53RecoveryReadinessRecoveryGroupLister{},
	})
}

type Route53RecoveryReadinessRecoveryGroupLister struct {
	mockSvc Route53RecoveryReadinessClient
}

func (l *Route53RecoveryReadinessRecoveryGroupLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)
	var resources []resource.Resource

	if !route53RecoveryInHomeRegion(opts) {
		return resources, nil
	}

	svc := newRoute53RecoveryReadinessClient(l.mockSvc, opts)

	paginator := route53recoveryreadiness.NewListRecoveryGroupsPaginator(svc,
		&route53recoveryreadiness.ListRecoveryGroupsInput{MaxResults: aws.Int32(100)})

	for paginator.HasMorePages() {
		resp, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for i := range resp.RecoveryGroups {
			item := &resp.RecoveryGroups[i]
			resources = append(resources, &Route53RecoveryReadinessRecoveryGroup{
				svc:  svc,
				ARN:  item.RecoveryGroupArn,
				Name: item.RecoveryGroupName,
				Tags: item.Tags,
			})
		}
	}

	return resources, nil
}

type Route53RecoveryReadinessRecoveryGroup struct {
	svc  Route53RecoveryReadinessClient
	ARN  *string
	Name *string
	Tags map[string]string
}

func (r *Route53RecoveryReadinessRecoveryGroup) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteRecoveryGroup(ctx, &route53recoveryreadiness.DeleteRecoveryGroupInput{
		RecoveryGroupName: r.Name,
	})
	return err
}

func (r *Route53RecoveryReadinessRecoveryGroup) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *Route53RecoveryReadinessRecoveryGroup) String() string {
	return *r.Name
}
