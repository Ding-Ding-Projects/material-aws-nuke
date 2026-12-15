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

const Route53RecoveryReadinessCellResource = "Route53RecoveryReadinessCell"

// Route53RecoveryReadinessClient is the subset of the Route 53 Recovery Readiness API used by the
// cell, readiness check, recovery group, resource set and cross-account authorization handlers.
//
// Like the recovery control configuration API, readiness is served from us-west-2 only, so the
// listers below are gated with route53RecoveryInHomeRegion.
type Route53RecoveryReadinessClient interface {
	ListCells(ctx context.Context, params *route53recoveryreadiness.ListCellsInput,
		optFns ...func(*route53recoveryreadiness.Options)) (*route53recoveryreadiness.ListCellsOutput, error)
	ListReadinessChecks(ctx context.Context, params *route53recoveryreadiness.ListReadinessChecksInput,
		optFns ...func(*route53recoveryreadiness.Options)) (*route53recoveryreadiness.ListReadinessChecksOutput, error)
	ListRecoveryGroups(ctx context.Context, params *route53recoveryreadiness.ListRecoveryGroupsInput,
		optFns ...func(*route53recoveryreadiness.Options)) (*route53recoveryreadiness.ListRecoveryGroupsOutput, error)
	ListResourceSets(ctx context.Context, params *route53recoveryreadiness.ListResourceSetsInput,
		optFns ...func(*route53recoveryreadiness.Options)) (*route53recoveryreadiness.ListResourceSetsOutput, error)
	ListCrossAccountAuthorizations(ctx context.Context,
		params *route53recoveryreadiness.ListCrossAccountAuthorizationsInput,
		optFns ...func(*route53recoveryreadiness.Options)) (*route53recoveryreadiness.ListCrossAccountAuthorizationsOutput, error)
	DeleteCell(ctx context.Context, params *route53recoveryreadiness.DeleteCellInput,
		optFns ...func(*route53recoveryreadiness.Options)) (*route53recoveryreadiness.DeleteCellOutput, error)
	DeleteReadinessCheck(ctx context.Context, params *route53recoveryreadiness.DeleteReadinessCheckInput,
		optFns ...func(*route53recoveryreadiness.Options)) (*route53recoveryreadiness.DeleteReadinessCheckOutput, error)
	DeleteRecoveryGroup(ctx context.Context, params *route53recoveryreadiness.DeleteRecoveryGroupInput,
		optFns ...func(*route53recoveryreadiness.Options)) (*route53recoveryreadiness.DeleteRecoveryGroupOutput, error)
	DeleteResourceSet(ctx context.Context, params *route53recoveryreadiness.DeleteResourceSetInput,
		optFns ...func(*route53recoveryreadiness.Options)) (*route53recoveryreadiness.DeleteResourceSetOutput, error)
	DeleteCrossAccountAuthorization(ctx context.Context,
		params *route53recoveryreadiness.DeleteCrossAccountAuthorizationInput,
		optFns ...func(*route53recoveryreadiness.Options)) (*route53recoveryreadiness.DeleteCrossAccountAuthorizationOutput, error)
}

// newRoute53RecoveryReadinessClient returns the mock when one is set, otherwise a real client.
func newRoute53RecoveryReadinessClient(
	mockSvc Route53RecoveryReadinessClient, opts *nuke.ListerOpts) Route53RecoveryReadinessClient {
	if mockSvc != nil {
		return mockSvc
	}
	return route53recoveryreadiness.NewFromConfig(*opts.Config)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     Route53RecoveryReadinessCellResource,
		Scope:    nuke.Account,
		Resource: &Route53RecoveryReadinessCell{},
		Lister:   &Route53RecoveryReadinessCellLister{},
		// Recovery groups reference cells and are removed first.
		DependsOn: []string{
			Route53RecoveryReadinessRecoveryGroupResource,
		},
	})
}

type Route53RecoveryReadinessCellLister struct {
	mockSvc Route53RecoveryReadinessClient
}

func (l *Route53RecoveryReadinessCellLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)
	var resources []resource.Resource

	if !route53RecoveryInHomeRegion(opts) {
		return resources, nil
	}

	svc := newRoute53RecoveryReadinessClient(l.mockSvc, opts)

	paginator := route53recoveryreadiness.NewListCellsPaginator(svc,
		&route53recoveryreadiness.ListCellsInput{MaxResults: aws.Int32(100)})

	for paginator.HasMorePages() {
		resp, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for i := range resp.Cells {
			cell := &resp.Cells[i]
			resources = append(resources, &Route53RecoveryReadinessCell{
				svc:  svc,
				ARN:  cell.CellArn,
				Name: cell.CellName,
				Tags: cell.Tags,
			})
		}
	}

	return resources, nil
}

type Route53RecoveryReadinessCell struct {
	svc  Route53RecoveryReadinessClient
	ARN  *string
	Name *string
	Tags map[string]string
}

func (r *Route53RecoveryReadinessCell) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteCell(ctx, &route53recoveryreadiness.DeleteCellInput{
		CellName: r.Name,
	})
	return err
}

func (r *Route53RecoveryReadinessCell) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *Route53RecoveryReadinessCell) String() string {
	return *r.Name
}
