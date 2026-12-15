package resources

import (
	"context"
	"fmt"

	"github.com/gotidy/ptr"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/rbin"
	rbintypes "github.com/aws/aws-sdk-go-v2/service/rbin/types"

	"github.com/ekristen/libnuke/pkg/registry"
	"github.com/ekristen/libnuke/pkg/resource"
	"github.com/ekristen/libnuke/pkg/types"

	"github.com/ekristen/aws-nuke/v3/pkg/nuke"
)

const RecycleBinRuleResource = "RecycleBinRule"

// RecycleBinRuleClient is the interface for the rbin operations that the RecycleBinRule lister and
// resource use. It exists so the List and Remove paths can be exercised with a mock.
type RecycleBinRuleClient interface {
	ListRules(ctx context.Context, params *rbin.ListRulesInput,
		optFns ...func(*rbin.Options)) (*rbin.ListRulesOutput, error)
	ListTagsForResource(ctx context.Context, params *rbin.ListTagsForResourceInput,
		optFns ...func(*rbin.Options)) (*rbin.ListTagsForResourceOutput, error)
	DeleteRule(ctx context.Context, params *rbin.DeleteRuleInput,
		optFns ...func(*rbin.Options)) (*rbin.DeleteRuleOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     RecycleBinRuleResource,
		Scope:    nuke.Account,
		Resource: &RecycleBinRule{},
		Lister:   &RecycleBinRuleLister{},
	})
}

type RecycleBinRuleLister struct {
	mockSvc RecycleBinRuleClient
}

// List returns the Recycle Bin retention rules. ListRules requires a resource type, so the lister
// queries every resource type that Recycle Bin supports.
func (l *RecycleBinRuleLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc RecycleBinRuleClient
	if l.mockSvc != nil {
		svc = l.mockSvc
	} else {
		svc = rbin.NewFromConfig(*opts.Config)
	}

	var resources []resource.Resource

	for _, resourceType := range rbintypes.ResourceType("").Values() {
		paginator := rbin.NewListRulesPaginator(svc, &rbin.ListRulesInput{
			ResourceType: resourceType,
			MaxResults:   aws.Int32(100),
		})

		for paginator.HasMorePages() {
			resp, err := paginator.NextPage(ctx)
			if err != nil {
				return nil, err
			}

			for i := range resp.Rules {
				item := &resp.Rules[i]
				newResource := &RecycleBinRule{
					svc:          svc,
					ID:           item.Identifier,
					ARN:          item.RuleArn,
					ResourceType: string(resourceType),
					LockState:    string(item.LockState),
					Description:  item.Description,
				}

				if item.RetentionPeriod != nil {
					newResource.RetentionPeriodValue = item.RetentionPeriod.RetentionPeriodValue
					newResource.RetentionPeriodUnit = string(item.RetentionPeriod.RetentionPeriodUnit)
				}

				if newResource.ARN != nil {
					tagsResp, err := svc.ListTagsForResource(ctx, &rbin.ListTagsForResourceInput{
						ResourceArn: newResource.ARN,
					})
					if err != nil {
						opts.Logger.WithError(err).Warnf("unable to fetch tags for RecycleBinRule: %s", *newResource.ARN)
					} else {
						newResource.Tags = make(map[string]string)
						for _, tag := range tagsResp.Tags {
							newResource.Tags[ptr.ToString(tag.Key)] = ptr.ToString(tag.Value)
						}
					}
				}

				resources = append(resources, newResource)
			}
		}
	}

	return resources, nil
}

type RecycleBinRule struct {
	svc                  RecycleBinRuleClient
	ID                   *string
	ARN                  *string
	ResourceType         string
	LockState            string
	Description          *string
	RetentionPeriodValue *int32
	RetentionPeriodUnit  string
	Tags                 map[string]string
}

// Filter skips locked rules. A locked rule cannot be deleted, and a rule that is pending unlock
// cannot be deleted until its unlock delay has passed.
func (r *RecycleBinRule) Filter() error {
	switch rbintypes.LockState(r.LockState) {
	case rbintypes.LockStateLocked:
		return fmt.Errorf("retention rule is locked")
	case rbintypes.LockStatePendingUnlock:
		return fmt.Errorf("retention rule is pending unlock")
	default:
		return nil
	}
}

func (r *RecycleBinRule) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteRule(ctx, &rbin.DeleteRuleInput{
		Identifier: r.ID,
	})
	return err
}

func (r *RecycleBinRule) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *RecycleBinRule) String() string {
	return ptr.ToString(r.ID)
}
