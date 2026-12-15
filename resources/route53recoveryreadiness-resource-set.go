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

const Route53RecoveryReadinessResourceSetResource = "Route53RecoveryReadinessResourceSet"

func init() {
	registry.Register(&registry.Registration{
		Name:     Route53RecoveryReadinessResourceSetResource,
		Scope:    nuke.Account,
		Resource: &Route53RecoveryReadinessResourceSet{},
		Lister:   &Route53RecoveryReadinessResourceSetLister{},
		// Readiness checks reference resource sets and are removed first.
		DependsOn: []string{
			Route53RecoveryReadinessReadinessCheckResource,
		},
	})
}

type Route53RecoveryReadinessResourceSetLister struct {
	mockSvc Route53RecoveryReadinessClient
}

func (l *Route53RecoveryReadinessResourceSetLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)
	var resources []resource.Resource

	if !route53RecoveryInHomeRegion(opts) {
		return resources, nil
	}

	svc := newRoute53RecoveryReadinessClient(l.mockSvc, opts)

	paginator := route53recoveryreadiness.NewListResourceSetsPaginator(svc,
		&route53recoveryreadiness.ListResourceSetsInput{MaxResults: aws.Int32(100)})

	for paginator.HasMorePages() {
		resp, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for i := range resp.ResourceSets {
			item := &resp.ResourceSets[i]
			resources = append(resources, &Route53RecoveryReadinessResourceSet{
				svc:  svc,
				ARN:  item.ResourceSetArn,
				Name: item.ResourceSetName,
				Type: item.ResourceSetType,
				Tags: item.Tags,
			})
		}
	}

	return resources, nil
}

type Route53RecoveryReadinessResourceSet struct {
	svc  Route53RecoveryReadinessClient
	ARN  *string
	Name *string
	Type *string
	Tags map[string]string
}

func (r *Route53RecoveryReadinessResourceSet) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteResourceSet(ctx, &route53recoveryreadiness.DeleteResourceSetInput{
		ResourceSetName: r.Name,
	})
	return err
}

func (r *Route53RecoveryReadinessResourceSet) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *Route53RecoveryReadinessResourceSet) String() string {
	return *r.Name
}
