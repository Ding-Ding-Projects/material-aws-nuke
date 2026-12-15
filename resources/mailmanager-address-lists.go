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

const MailManagerAddressListResource = "MailManagerAddressList"

// MailManagerAddressListClient is the interface for the mailmanager operations
// that the MailManagerAddressList lister and resource use. It exists so the List and Remove paths
// can be exercised with a mock.
type MailManagerAddressListClient interface {
	ListAddressLists(ctx context.Context,
		params *mailmanager.ListAddressListsInput, optFns ...func(*mailmanager.Options),
	) (*mailmanager.ListAddressListsOutput, error)
	ListTagsForResource(ctx context.Context,
		params *mailmanager.ListTagsForResourceInput, optFns ...func(*mailmanager.Options),
	) (*mailmanager.ListTagsForResourceOutput, error)
	DeleteAddressList(ctx context.Context,
		params *mailmanager.DeleteAddressListInput, optFns ...func(*mailmanager.Options),
	) (*mailmanager.DeleteAddressListOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     MailManagerAddressListResource,
		Scope:    nuke.Account,
		Resource: &MailManagerAddressList{},
		Lister:   &MailManagerAddressListLister{},
	})
}

type MailManagerAddressListLister struct {
	mockSvc MailManagerAddressListClient
}

func (l *MailManagerAddressListLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc MailManagerAddressListClient
	if l.mockSvc != nil {
		svc = l.mockSvc
	} else {
		svc = mailmanager.NewFromConfig(*opts.Config)
	}

	var resources []resource.Resource

	paginator := mailmanager.NewListAddressListsPaginator(svc, &mailmanager.ListAddressListsInput{
		PageSize: aws.Int32(50),
	})

	for paginator.HasMorePages() {
		resp, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for i := range resp.AddressLists {
			item := &resp.AddressLists[i]
			newResource := &MailManagerAddressList{
				svc:           svc,
				ID:            item.AddressListId,
				Name:          item.AddressListName,
				ARN:           item.AddressListArn,
				CreatedAt:     item.CreatedTimestamp,
				LastUpdatedAt: item.LastUpdatedTimestamp,
			}

			if newResource.ARN != nil {
				tagsResp, err := svc.ListTagsForResource(ctx, &mailmanager.ListTagsForResourceInput{
					ResourceArn: newResource.ARN,
				})
				if err != nil {
					opts.Logger.WithError(err).Warnf("unable to fetch tags for MailManagerAddressList: %s", *newResource.ARN)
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

type MailManagerAddressList struct {
	svc           MailManagerAddressListClient
	ID            *string
	Name          *string
	ARN           *string
	CreatedAt     *time.Time
	LastUpdatedAt *time.Time
	Tags          map[string]string
}

func (r *MailManagerAddressList) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteAddressList(ctx, &mailmanager.DeleteAddressListInput{
		AddressListId: r.ID,
	})
	return err
}

// DependsOn returns the resource types that must be removed before this one.
func (r *MailManagerAddressList) DependsOn() []string {
	return []string{
		MailManagerRuleSetResource,
		MailManagerTrafficPolicyResource,
	}
}

func (r *MailManagerAddressList) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *MailManagerAddressList) String() string {
	return ptr.ToString(r.Name)
}
