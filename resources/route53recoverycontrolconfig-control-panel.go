package resources

import (
	"context"
	"errors"

	"github.com/gotidy/ptr"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/route53recoverycontrolconfig"
	arcconfigtypes "github.com/aws/aws-sdk-go-v2/service/route53recoverycontrolconfig/types"

	"github.com/ekristen/libnuke/pkg/registry"
	"github.com/ekristen/libnuke/pkg/resource"
	"github.com/ekristen/libnuke/pkg/types"

	"github.com/ekristen/aws-nuke/v3/pkg/nuke"
)

const Route53RecoveryControlConfigControlPanelResource = "Route53RecoveryControlConfigControlPanel"

func init() {
	registry.Register(&registry.Registration{
		Name:     Route53RecoveryControlConfigControlPanelResource,
		Scope:    nuke.Account,
		Resource: &Route53RecoveryControlConfigControlPanel{},
		Lister:   &Route53RecoveryControlConfigControlPanelLister{},
		DependsOn: []string{
			Route53RecoveryControlConfigRoutingControlResource,
			Route53RecoveryControlConfigSafetyRuleResource,
		},
	})
}

type Route53RecoveryControlConfigControlPanelLister struct {
	mockSvc Route53RecoveryControlConfigClient
}

// listRoute53RecoveryControlConfigControlPanels returns every control panel visible to the account.
func listRoute53RecoveryControlConfigControlPanels(ctx context.Context,
	svc Route53RecoveryControlConfigClient) ([]arcconfigtypes.ControlPanel, error) {
	var panels []arcconfigtypes.ControlPanel

	paginator := route53recoverycontrolconfig.NewListControlPanelsPaginator(svc,
		&route53recoverycontrolconfig.ListControlPanelsInput{MaxResults: aws.Int32(100)})

	for paginator.HasMorePages() {
		resp, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}
		panels = append(panels, resp.ControlPanels...)
	}

	return panels, nil
}

func (l *Route53RecoveryControlConfigControlPanelLister) List(
	ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)
	var resources []resource.Resource

	if !route53RecoveryInHomeRegion(opts) {
		return resources, nil
	}

	svc := newRoute53RecoveryControlConfigClient(l.mockSvc, opts)

	panels, err := listRoute53RecoveryControlConfigControlPanels(ctx, svc)
	if err != nil {
		return nil, err
	}

	for i := range panels {
		panel := &panels[i]

		var tags map[string]string
		if !ptr.ToBool(panel.DefaultControlPanel) {
			tags = route53RecoveryControlConfigTags(ctx, svc, opts, panel.ControlPanelArn)
		}

		resources = append(resources, &Route53RecoveryControlConfigControlPanel{
			svc:                 svc,
			accountID:           opts.AccountID,
			ARN:                 panel.ControlPanelArn,
			Name:                panel.Name,
			ClusterARN:          panel.ClusterArn,
			Status:              string(panel.Status),
			DefaultControlPanel: panel.DefaultControlPanel,
			RoutingControlCount: panel.RoutingControlCount,
			Owner:               panel.Owner,
			Tags:                tags,
		})
	}

	return resources, nil
}

type Route53RecoveryControlConfigControlPanel struct {
	svc                 Route53RecoveryControlConfigClient
	accountID           *string
	ARN                 *string
	Name                *string
	ClusterARN          *string
	Status              string
	DefaultControlPanel *bool
	RoutingControlCount *int32
	Owner               *string
	Tags                map[string]string
}

func (r *Route53RecoveryControlConfigControlPanel) Filter() error {
	if ptr.ToBool(r.DefaultControlPanel) {
		return errors.New("default control panel is deleted together with its cluster")
	}
	if r.Status == string(arcconfigtypes.StatusPendingDeletion) {
		return errors.New("control panel is already being deleted")
	}
	return route53RecoveryControlConfigOwnerFilter(r.Owner, r.accountID)
}

func (r *Route53RecoveryControlConfigControlPanel) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteControlPanel(ctx, &route53recoverycontrolconfig.DeleteControlPanelInput{
		ControlPanelArn: r.ARN,
	})
	return err
}

func (r *Route53RecoveryControlConfigControlPanel) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *Route53RecoveryControlConfigControlPanel) String() string {
	return *r.Name
}
