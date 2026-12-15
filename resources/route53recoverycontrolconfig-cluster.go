package resources

import (
	"context"
	"errors"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/route53recoverycontrolconfig"
	arcconfigtypes "github.com/aws/aws-sdk-go-v2/service/route53recoverycontrolconfig/types"

	"github.com/ekristen/libnuke/pkg/registry"
	"github.com/ekristen/libnuke/pkg/resource"
	"github.com/ekristen/libnuke/pkg/types"

	"github.com/ekristen/aws-nuke/v3/pkg/nuke"
)

const Route53RecoveryControlConfigClusterResource = "Route53RecoveryControlConfigCluster"

// route53RecoveryHomeRegion is the Region that hosts the Route 53 Application Recovery Controller
// configuration and readiness APIs. Both APIs are global: every cluster, control panel, readiness
// check and cell in the account is managed through us-west-2 whichever Region it protects.
//
// The other Route 53 handlers rely on the global pseudo-region guard in pkg/awsutil, which is keyed
// on the "Route 53" service ID. The recovery services carry their own service IDs, so that guard
// does not apply to them, and the SDK resolves the configuration API to us-west-2 from every Region
// in the partition. Without a gate the same items would be listed, and deleted, once per Region.
// The listers therefore only return items when the scan reaches us-west-2.
const route53RecoveryHomeRegion = "us-west-2"

// route53RecoveryInHomeRegion reports whether the current scan Region is the one that owns the
// Route 53 Application Recovery Controller configuration and readiness resources.
func route53RecoveryInHomeRegion(opts *nuke.ListerOpts) bool {
	return opts.Region != nil && opts.Region.Name == route53RecoveryHomeRegion
}

// Route53RecoveryControlConfigClient is the subset of the Route 53 Recovery Control Config API used
// by the cluster, control panel, routing control and safety rule handlers.
type Route53RecoveryControlConfigClient interface {
	ListClusters(ctx context.Context, params *route53recoverycontrolconfig.ListClustersInput,
		optFns ...func(*route53recoverycontrolconfig.Options)) (*route53recoverycontrolconfig.ListClustersOutput, error)
	ListControlPanels(ctx context.Context, params *route53recoverycontrolconfig.ListControlPanelsInput,
		optFns ...func(*route53recoverycontrolconfig.Options)) (*route53recoverycontrolconfig.ListControlPanelsOutput, error)
	ListRoutingControls(ctx context.Context, params *route53recoverycontrolconfig.ListRoutingControlsInput,
		optFns ...func(*route53recoverycontrolconfig.Options)) (*route53recoverycontrolconfig.ListRoutingControlsOutput, error)
	ListSafetyRules(ctx context.Context, params *route53recoverycontrolconfig.ListSafetyRulesInput,
		optFns ...func(*route53recoverycontrolconfig.Options)) (*route53recoverycontrolconfig.ListSafetyRulesOutput, error)
	ListTagsForResource(ctx context.Context, params *route53recoverycontrolconfig.ListTagsForResourceInput,
		optFns ...func(*route53recoverycontrolconfig.Options)) (*route53recoverycontrolconfig.ListTagsForResourceOutput, error)
	DeleteCluster(ctx context.Context, params *route53recoverycontrolconfig.DeleteClusterInput,
		optFns ...func(*route53recoverycontrolconfig.Options)) (*route53recoverycontrolconfig.DeleteClusterOutput, error)
	DeleteControlPanel(ctx context.Context, params *route53recoverycontrolconfig.DeleteControlPanelInput,
		optFns ...func(*route53recoverycontrolconfig.Options)) (*route53recoverycontrolconfig.DeleteControlPanelOutput, error)
	DeleteRoutingControl(ctx context.Context, params *route53recoverycontrolconfig.DeleteRoutingControlInput,
		optFns ...func(*route53recoverycontrolconfig.Options)) (*route53recoverycontrolconfig.DeleteRoutingControlOutput, error)
	DeleteSafetyRule(ctx context.Context, params *route53recoverycontrolconfig.DeleteSafetyRuleInput,
		optFns ...func(*route53recoverycontrolconfig.Options)) (*route53recoverycontrolconfig.DeleteSafetyRuleOutput, error)
}

// newRoute53RecoveryControlConfigClient returns the mock when one is set, otherwise a real client.
func newRoute53RecoveryControlConfigClient(
	mockSvc Route53RecoveryControlConfigClient, opts *nuke.ListerOpts) Route53RecoveryControlConfigClient {
	if mockSvc != nil {
		return mockSvc
	}
	return route53recoverycontrolconfig.NewFromConfig(*opts.Config)
}

// route53RecoveryControlConfigOwnerFilter rejects items that another account shared with this one.
func route53RecoveryControlConfigOwnerFilter(owner, accountID *string) error {
	if owner != nil && accountID != nil && *owner != "" && *owner != *accountID {
		return errors.New("owned by another account")
	}
	return nil
}

// route53RecoveryControlConfigTags returns the tags of an item, logging rather than failing when
// they cannot be read.
func route53RecoveryControlConfigTags(ctx context.Context, svc Route53RecoveryControlConfigClient,
	opts *nuke.ListerOpts, arn *string) map[string]string {
	if arn == nil {
		return nil
	}

	resp, err := svc.ListTagsForResource(ctx, &route53recoverycontrolconfig.ListTagsForResourceInput{
		ResourceArn: arn,
	})
	if err != nil {
		opts.Logger.WithError(err).Warnf("unable to fetch tags for %s", *arn)
		return nil
	}

	return resp.Tags
}

func init() {
	registry.Register(&registry.Registration{
		Name:     Route53RecoveryControlConfigClusterResource,
		Scope:    nuke.Account,
		Resource: &Route53RecoveryControlConfigCluster{},
		Lister:   &Route53RecoveryControlConfigClusterLister{},
		DependsOn: []string{
			Route53RecoveryControlConfigControlPanelResource,
			Route53RecoveryControlConfigRoutingControlResource,
		},
	})
}

type Route53RecoveryControlConfigClusterLister struct {
	mockSvc Route53RecoveryControlConfigClient
}

func (l *Route53RecoveryControlConfigClusterLister) List(
	ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)
	var resources []resource.Resource

	if !route53RecoveryInHomeRegion(opts) {
		return resources, nil
	}

	svc := newRoute53RecoveryControlConfigClient(l.mockSvc, opts)

	paginator := route53recoverycontrolconfig.NewListClustersPaginator(svc,
		&route53recoverycontrolconfig.ListClustersInput{MaxResults: aws.Int32(100)})

	for paginator.HasMorePages() {
		resp, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for i := range resp.Clusters {
			cluster := &resp.Clusters[i]
			resources = append(resources, &Route53RecoveryControlConfigCluster{
				svc:         svc,
				accountID:   opts.AccountID,
				ARN:         cluster.ClusterArn,
				Name:        cluster.Name,
				Status:      string(cluster.Status),
				NetworkType: string(cluster.NetworkType),
				Owner:       cluster.Owner,
				Tags:        route53RecoveryControlConfigTags(ctx, svc, opts, cluster.ClusterArn),
			})
		}
	}

	return resources, nil
}

type Route53RecoveryControlConfigCluster struct {
	svc         Route53RecoveryControlConfigClient
	accountID   *string
	ARN         *string
	Name        *string
	Status      string
	NetworkType string
	Owner       *string
	Tags        map[string]string
}

func (r *Route53RecoveryControlConfigCluster) Filter() error {
	if r.Status == string(arcconfigtypes.StatusPendingDeletion) {
		return errors.New("cluster is already being deleted")
	}
	return route53RecoveryControlConfigOwnerFilter(r.Owner, r.accountID)
}

// Remove deletes the cluster. The cluster's default control panel is deleted with it.
func (r *Route53RecoveryControlConfigCluster) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteCluster(ctx, &route53recoverycontrolconfig.DeleteClusterInput{
		ClusterArn: r.ARN,
	})
	return err
}

func (r *Route53RecoveryControlConfigCluster) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *Route53RecoveryControlConfigCluster) String() string {
	return *r.Name
}
