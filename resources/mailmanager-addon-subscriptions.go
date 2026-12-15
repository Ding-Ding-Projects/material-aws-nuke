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

const MailManagerAddonSubscriptionResource = "MailManagerAddonSubscription"

// MailManagerAddonSubscriptionClient is the interface for the mailmanager operations
// that the MailManagerAddonSubscription lister and resource use. It exists so the List and Remove paths
// can be exercised with a mock.
type MailManagerAddonSubscriptionClient interface {
	ListAddonSubscriptions(ctx context.Context,
		params *mailmanager.ListAddonSubscriptionsInput, optFns ...func(*mailmanager.Options),
	) (*mailmanager.ListAddonSubscriptionsOutput, error)
	ListTagsForResource(ctx context.Context,
		params *mailmanager.ListTagsForResourceInput, optFns ...func(*mailmanager.Options),
	) (*mailmanager.ListTagsForResourceOutput, error)
	DeleteAddonSubscription(ctx context.Context,
		params *mailmanager.DeleteAddonSubscriptionInput, optFns ...func(*mailmanager.Options),
	) (*mailmanager.DeleteAddonSubscriptionOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     MailManagerAddonSubscriptionResource,
		Scope:    nuke.Account,
		Resource: &MailManagerAddonSubscription{},
		Lister:   &MailManagerAddonSubscriptionLister{},
	})
}

type MailManagerAddonSubscriptionLister struct {
	mockSvc MailManagerAddonSubscriptionClient
}

func (l *MailManagerAddonSubscriptionLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc MailManagerAddonSubscriptionClient
	if l.mockSvc != nil {
		svc = l.mockSvc
	} else {
		svc = mailmanager.NewFromConfig(*opts.Config)
	}

	var resources []resource.Resource

	paginator := mailmanager.NewListAddonSubscriptionsPaginator(svc, &mailmanager.ListAddonSubscriptionsInput{
		PageSize: aws.Int32(50),
	})

	for paginator.HasMorePages() {
		resp, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for i := range resp.AddonSubscriptions {
			item := &resp.AddonSubscriptions[i]
			newResource := &MailManagerAddonSubscription{
				svc:       svc,
				ID:        item.AddonSubscriptionId,
				ARN:       item.AddonSubscriptionArn,
				AddonName: item.AddonName,
				CreatedAt: item.CreatedTimestamp,
			}

			if newResource.ARN != nil {
				tagsResp, err := svc.ListTagsForResource(ctx, &mailmanager.ListTagsForResourceInput{
					ResourceArn: newResource.ARN,
				})
				if err != nil {
					opts.Logger.WithError(err).Warnf("unable to fetch tags for MailManagerAddonSubscription: %s", *newResource.ARN)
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

type MailManagerAddonSubscription struct {
	svc       MailManagerAddonSubscriptionClient
	ID        *string
	ARN       *string
	AddonName *string
	CreatedAt *time.Time
	Tags      map[string]string
}

func (r *MailManagerAddonSubscription) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteAddonSubscription(ctx, &mailmanager.DeleteAddonSubscriptionInput{
		AddonSubscriptionId: r.ID,
	})
	return err
}

// DependsOn returns the resource types that must be removed before this one.
func (r *MailManagerAddonSubscription) DependsOn() []string {
	return []string{
		MailManagerAddonInstanceResource,
	}
}

func (r *MailManagerAddonSubscription) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *MailManagerAddonSubscription) String() string {
	return ptr.ToString(r.ID)
}
