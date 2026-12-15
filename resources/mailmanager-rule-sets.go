package resources

import (
	"context"
	"time"

	"github.com/gotidy/ptr"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/mailmanager"

	"github.com/ekristen/libnuke/pkg/registry"
	"github.com/ekristen/libnuke/pkg/resource"
	"github.com/ekristen/libnuke/pkg/types"

	"github.com/ekristen/aws-nuke/v3/pkg/nuke"
)

const MailManagerRuleSetResource = "MailManagerRuleSet"

// MailManagerRuleSetClient is the interface for the mailmanager operations
// that the MailManagerRuleSet lister and resource use. It exists so the List and Remove paths
// can be exercised with a mock.
type MailManagerRuleSetClient interface {
	ListRuleSets(ctx context.Context,
		params *mailmanager.ListRuleSetsInput, optFns ...func(*mailmanager.Options),
	) (*mailmanager.ListRuleSetsOutput, error)
	DeleteRuleSet(ctx context.Context,
		params *mailmanager.DeleteRuleSetInput, optFns ...func(*mailmanager.Options),
	) (*mailmanager.DeleteRuleSetOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     MailManagerRuleSetResource,
		Scope:    nuke.Account,
		Resource: &MailManagerRuleSet{},
		Lister:   &MailManagerRuleSetLister{},
	})
}

type MailManagerRuleSetLister struct {
	mockSvc MailManagerRuleSetClient
}

func (l *MailManagerRuleSetLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc MailManagerRuleSetClient
	if l.mockSvc != nil {
		svc = l.mockSvc
	} else {
		svc = mailmanager.NewFromConfig(*opts.Config)
	}

	var resources []resource.Resource

	paginator := mailmanager.NewListRuleSetsPaginator(svc, &mailmanager.ListRuleSetsInput{
		PageSize: aws.Int32(50),
	})

	for paginator.HasMorePages() {
		resp, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for i := range resp.RuleSets {
			item := &resp.RuleSets[i]
			newResource := &MailManagerRuleSet{
				svc:            svc,
				ID:             item.RuleSetId,
				Name:           item.RuleSetName,
				LastModifiedAt: item.LastModificationDate,
			}

			resources = append(resources, newResource)
		}
	}

	return resources, nil
}

type MailManagerRuleSet struct {
	svc            MailManagerRuleSetClient
	ID             *string
	Name           *string
	LastModifiedAt *time.Time
}

func (r *MailManagerRuleSet) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteRuleSet(ctx, &mailmanager.DeleteRuleSetInput{
		RuleSetId: r.ID,
	})
	return err
}

// DependsOn returns the resource types that must be removed before this one.
func (r *MailManagerRuleSet) DependsOn() []string {
	return []string{
		MailManagerIngressPointResource,
	}
}

func (r *MailManagerRuleSet) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *MailManagerRuleSet) String() string {
	return ptr.ToString(r.Name)
}
