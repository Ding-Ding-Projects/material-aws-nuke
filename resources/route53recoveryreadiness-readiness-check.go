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

const Route53RecoveryReadinessReadinessCheckResource = "Route53RecoveryReadinessReadinessCheck"

func init() {
	registry.Register(&registry.Registration{
		Name:     Route53RecoveryReadinessReadinessCheckResource,
		Scope:    nuke.Account,
		Resource: &Route53RecoveryReadinessReadinessCheck{},
		Lister:   &Route53RecoveryReadinessReadinessCheckLister{},
	})
}

type Route53RecoveryReadinessReadinessCheckLister struct {
	mockSvc Route53RecoveryReadinessClient
}

func (l *Route53RecoveryReadinessReadinessCheckLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)
	var resources []resource.Resource

	if !route53RecoveryInHomeRegion(opts) {
		return resources, nil
	}

	svc := newRoute53RecoveryReadinessClient(l.mockSvc, opts)

	paginator := route53recoveryreadiness.NewListReadinessChecksPaginator(svc,
		&route53recoveryreadiness.ListReadinessChecksInput{MaxResults: aws.Int32(100)})

	for paginator.HasMorePages() {
		resp, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for i := range resp.ReadinessChecks {
			item := &resp.ReadinessChecks[i]
			resources = append(resources, &Route53RecoveryReadinessReadinessCheck{
				svc:         svc,
				ARN:         item.ReadinessCheckArn,
				Name:        item.ReadinessCheckName,
				ResourceSet: item.ResourceSet,
				Tags:        item.Tags,
			})
		}
	}

	return resources, nil
}

type Route53RecoveryReadinessReadinessCheck struct {
	svc         Route53RecoveryReadinessClient
	ARN         *string
	Name        *string
	ResourceSet *string
	Tags        map[string]string
}

func (r *Route53RecoveryReadinessReadinessCheck) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteReadinessCheck(ctx, &route53recoveryreadiness.DeleteReadinessCheckInput{
		ReadinessCheckName: r.Name,
	})
	return err
}

func (r *Route53RecoveryReadinessReadinessCheck) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *Route53RecoveryReadinessReadinessCheck) String() string {
	return *r.Name
}
