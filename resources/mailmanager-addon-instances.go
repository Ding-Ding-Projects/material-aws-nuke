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

const MailManagerAddonInstanceResource = "MailManagerAddonInstance"

// MailManagerAddonInstanceClient is the interface for the mailmanager operations
// that the MailManagerAddonInstance lister and resource use. It exists so the List and Remove paths
// can be exercised with a mock.
type MailManagerAddonInstanceClient interface {
	ListAddonInstances(ctx context.Context,
		params *mailmanager.ListAddonInstancesInput, optFns ...func(*mailmanager.Options),
	) (*mailmanager.ListAddonInstancesOutput, error)
	ListTagsForResource(ctx context.Context,
		params *mailmanager.ListTagsForResourceInput, optFns ...func(*mailmanager.Options),
	) (*mailmanager.ListTagsForResourceOutput, error)
	DeleteAddonInstance(ctx context.Context,
		params *mailmanager.DeleteAddonInstanceInput, optFns ...func(*mailmanager.Options),
	) (*mailmanager.DeleteAddonInstanceOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     MailManagerAddonInstanceResource,
		Scope:    nuke.Account,
		Resource: &MailManagerAddonInstance{},
		Lister:   &MailManagerAddonInstanceLister{},
	})
}

type MailManagerAddonInstanceLister struct {
	mockSvc MailManagerAddonInstanceClient
}

func (l *MailManagerAddonInstanceLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc MailManagerAddonInstanceClient
	if l.mockSvc != nil {
		svc = l.mockSvc
	} else {
		svc = mailmanager.NewFromConfig(*opts.Config)
	}

	var resources []resource.Resource

	paginator := mailmanager.NewListAddonInstancesPaginator(svc, &mailmanager.ListAddonInstancesInput{
		PageSize: aws.Int32(50),
	})

	for paginator.HasMorePages() {
		resp, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for i := range resp.AddonInstances {
			item := &resp.AddonInstances[i]
			newResource := &MailManagerAddonInstance{
				svc:                 svc,
				ID:                  item.AddonInstanceId,
				ARN:                 item.AddonInstanceArn,
				AddonName:           item.AddonName,
				AddonSubscriptionID: item.AddonSubscriptionId,
				CreatedAt:           item.CreatedTimestamp,
			}

			if newResource.ARN != nil {
				tagsResp, err := svc.ListTagsForResource(ctx, &mailmanager.ListTagsForResourceInput{
					ResourceArn: newResource.ARN,
				})
				if err != nil {
					opts.Logger.WithError(err).Warnf("unable to fetch tags for MailManagerAddonInstance: %s", *newResource.ARN)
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

	return resources, nil
}

type MailManagerAddonInstance struct {
	svc                 MailManagerAddonInstanceClient
	ID                  *string
	ARN                 *string
	AddonName           *string
	AddonSubscriptionID *string
	CreatedAt           *time.Time
	Tags                map[string]string
}

func (r *MailManagerAddonInstance) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteAddonInstance(ctx, &mailmanager.DeleteAddonInstanceInput{
		AddonInstanceId: r.ID,
	})
	return err
}

// DependsOn returns the resource types that must be removed before this one.
func (r *MailManagerAddonInstance) DependsOn() []string {
	return []string{
		MailManagerRuleSetResource,
		MailManagerTrafficPolicyResource,
	}
}

func (r *MailManagerAddonInstance) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *MailManagerAddonInstance) String() string {
	return ptr.ToString(r.ID)
}
