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

const Route53RecoveryControlConfigSafetyRuleResource = "Route53RecoveryControlConfigSafetyRule"

func init() {
	registry.Register(&registry.Registration{
		Name:     Route53RecoveryControlConfigSafetyRuleResource,
		Scope:    nuke.Account,
		Resource: &Route53RecoveryControlConfigSafetyRule{},
		Lister:   &Route53RecoveryControlConfigSafetyRuleLister{},
	})
}

type Route53RecoveryControlConfigSafetyRuleLister struct {
	mockSvc Route53RecoveryControlConfigClient
}

func (l *Route53RecoveryControlConfigSafetyRuleLister) List(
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
		paginator := route53recoverycontrolconfig.NewListSafetyRulesPaginator(svc,
			&route53recoverycontrolconfig.ListSafetyRulesInput{
				ControlPanelArn: panels[i].ControlPanelArn,
				MaxResults:      aws.Int32(100),
			})

		for paginator.HasMorePages() {
			resp, err := paginator.NextPage(ctx)
			if err != nil {
				return nil, err
			}

			for _, rule := range resp.SafetyRules {
				switch {
				case rule.ASSERTION != nil:
					resources = append(resources, &Route53RecoveryControlConfigSafetyRule{
						svc:             svc,
						accountID:       opts.AccountID,
						ARN:             rule.ASSERTION.SafetyRuleArn,
						Name:            rule.ASSERTION.Name,
						Type:            "ASSERTION",
						ControlPanelARN: rule.ASSERTION.ControlPanelArn,
						Status:          string(rule.ASSERTION.Status),
						Owner:           rule.ASSERTION.Owner,
					})
				case rule.GATING != nil:
					resources = append(resources, &Route53RecoveryControlConfigSafetyRule{
						svc:             svc,
						accountID:       opts.AccountID,
						ARN:             rule.GATING.SafetyRuleArn,
						Name:            rule.GATING.Name,
						Type:            "GATING",
						ControlPanelARN: rule.GATING.ControlPanelArn,
						Status:          string(rule.GATING.Status),
						Owner:           rule.GATING.Owner,
					})
				}
			}
		}
	}

	return resources, nil
}

type Route53RecoveryControlConfigSafetyRule struct {
	svc             Route53RecoveryControlConfigClient
	accountID       *string
	ARN             *string
	Name            *string
	Type            string
	ControlPanelARN *string
	Status          string
	Owner           *string
}

func (r *Route53RecoveryControlConfigSafetyRule) Filter() error {
	if r.Status == string(arcconfigtypes.StatusPendingDeletion) {
		return errors.New("safety rule is already being deleted")
	}
	return route53RecoveryControlConfigOwnerFilter(r.Owner, r.accountID)
}

func (r *Route53RecoveryControlConfigSafetyRule) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteSafetyRule(ctx, &route53recoverycontrolconfig.DeleteSafetyRuleInput{
		SafetyRuleArn: r.ARN,
	})
	return err
}

func (r *Route53RecoveryControlConfigSafetyRule) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *Route53RecoveryControlConfigSafetyRule) String() string {
	return *r.Name
}
