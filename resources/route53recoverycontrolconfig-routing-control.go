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

const Route53RecoveryControlConfigRoutingControlResource = "Route53RecoveryControlConfigRoutingControl"

func init() {
	registry.Register(&registry.Registration{
		Name:     Route53RecoveryControlConfigRoutingControlResource,
		Scope:    nuke.Account,
		Resource: &Route53RecoveryControlConfigRoutingControl{},
		Lister:   &Route53RecoveryControlConfigRoutingControlLister{},
		// Safety rules reference routing controls and must go first.
		DependsOn: []string{
			Route53RecoveryControlConfigSafetyRuleResource,
		},
	})
}

type Route53RecoveryControlConfigRoutingControlLister struct {
	mockSvc Route53RecoveryControlConfigClient
}

// List walks every control panel, including the default ones, because routing controls created in
// a default control panel must be removed before the cluster that owns it.
func (l *Route53RecoveryControlConfigRoutingControlLister) List(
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
		paginator := route53recoverycontrolconfig.NewListRoutingControlsPaginator(svc,
			&route53recoverycontrolconfig.ListRoutingControlsInput{
				ControlPanelArn: panels[i].ControlPanelArn,
				MaxResults:      aws.Int32(100),
			})

		for paginator.HasMorePages() {
			resp, err := paginator.NextPage(ctx)
			if err != nil {
				return nil, err
			}

			for j := range resp.RoutingControls {
				rc := &resp.RoutingControls[j]
				resources = append(resources, &Route53RecoveryControlConfigRoutingControl{
					svc:             svc,
					accountID:       opts.AccountID,
					ARN:             rc.RoutingControlArn,
					Name:            rc.Name,
					ControlPanelARN: rc.ControlPanelArn,
					Status:          string(rc.Status),
					Owner:           rc.Owner,
				})
			}
		}
	}

	return resources, nil
}

type Route53RecoveryControlConfigRoutingControl struct {
	svc             Route53RecoveryControlConfigClient
	accountID       *string
	ARN             *string
	Name            *string
	ControlPanelARN *string
	Status          string
	Owner           *string
}

func (r *Route53RecoveryControlConfigRoutingControl) Filter() error {
	if r.Status == string(arcconfigtypes.StatusPendingDeletion) {
		return errors.New("routing control is already being deleted")
	}
	return route53RecoveryControlConfigOwnerFilter(r.Owner, r.accountID)
}

func (r *Route53RecoveryControlConfigRoutingControl) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteRoutingControl(ctx, &route53recoverycontrolconfig.DeleteRoutingControlInput{
		RoutingControlArn: r.ARN,
	})
	return err
}

func (r *Route53RecoveryControlConfigRoutingControl) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *Route53RecoveryControlConfigRoutingControl) String() string {
	return *r.Name
}
