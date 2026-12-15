package resources

import (
	"context"
	"time"

	"github.com/gotidy/ptr"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/chimesdkvoice"

	"github.com/ekristen/libnuke/pkg/registry"
	"github.com/ekristen/libnuke/pkg/resource"
	"github.com/ekristen/libnuke/pkg/types"

	"github.com/ekristen/aws-nuke/v3/pkg/nuke"
)

const ChimeSDKVoiceSIPRuleResource = "ChimeSDKVoiceSIPRule"

// ChimeSDKVoiceSIPRuleClient is the subset of the Chime SDK Voice API used by the SIP rule lister and
// resource, so both can be exercised with a mock.
type ChimeSDKVoiceSIPRuleClient interface {
	ListSipRules(ctx context.Context, params *chimesdkvoice.ListSipRulesInput,
		optFns ...func(*chimesdkvoice.Options)) (*chimesdkvoice.ListSipRulesOutput, error)
	UpdateSipRule(ctx context.Context, params *chimesdkvoice.UpdateSipRuleInput,
		optFns ...func(*chimesdkvoice.Options)) (*chimesdkvoice.UpdateSipRuleOutput, error)
	DeleteSipRule(ctx context.Context, params *chimesdkvoice.DeleteSipRuleInput,
		optFns ...func(*chimesdkvoice.Options)) (*chimesdkvoice.DeleteSipRuleOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     ChimeSDKVoiceSIPRuleResource,
		Scope:    nuke.Account,
		Resource: &ChimeSDKVoiceSIPRule{},
		Lister:   &ChimeSDKVoiceSIPRuleLister{},
	})
}

type ChimeSDKVoiceSIPRuleLister struct {
	mockSvc ChimeSDKVoiceSIPRuleClient
}

func (l *ChimeSDKVoiceSIPRuleLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc ChimeSDKVoiceSIPRuleClient
	if l.mockSvc != nil {
		svc = l.mockSvc
	} else {
		svc = chimesdkvoice.NewFromConfig(*opts.Config)
	}

	var resources []resource.Resource

	paginator := chimesdkvoice.NewListSipRulesPaginator(svc, &chimesdkvoice.ListSipRulesInput{})

	for paginator.HasMorePages() {
		resp, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for i := range resp.SipRules {
			rule := &resp.SipRules[i]
			resources = append(resources, &ChimeSDKVoiceSIPRule{
				svc:          svc,
				ID:           rule.SipRuleId,
				Name:         rule.Name,
				TriggerType:  string(rule.TriggerType),
				TriggerValue: rule.TriggerValue,
				Disabled:     rule.Disabled,
				CreatedAt:    rule.CreatedTimestamp,
			})
		}
	}

	return resources, nil
}

type ChimeSDKVoiceSIPRule struct {
	svc          ChimeSDKVoiceSIPRuleClient
	ID           *string
	Name         *string
	TriggerType  string
	TriggerValue *string
	Disabled     *bool
	CreatedAt    *time.Time
}

// Remove disables the SIP rule first when it is enabled, because an enabled SIP rule cannot be deleted.
func (r *ChimeSDKVoiceSIPRule) Remove(ctx context.Context) error {
	if !ptr.ToBool(r.Disabled) {
		if _, err := r.svc.UpdateSipRule(ctx, &chimesdkvoice.UpdateSipRuleInput{
			SipRuleId: r.ID,
			Name:      r.Name,
			Disabled:  aws.Bool(true),
		}); err != nil {
			return err
		}
		r.Disabled = aws.Bool(true)
	}

	_, err := r.svc.DeleteSipRule(ctx, &chimesdkvoice.DeleteSipRuleInput{
		SipRuleId: r.ID,
	})
	return err
}

func (r *ChimeSDKVoiceSIPRule) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *ChimeSDKVoiceSIPRule) String() string {
	return *r.Name
}
