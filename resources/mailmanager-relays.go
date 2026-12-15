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

const MailManagerRelayResource = "MailManagerRelay"

// MailManagerRelayClient is the interface for the mailmanager operations
// that the MailManagerRelay lister and resource use. It exists so the List and Remove paths
// can be exercised with a mock.
type MailManagerRelayClient interface {
	ListRelays(ctx context.Context,
		params *mailmanager.ListRelaysInput, optFns ...func(*mailmanager.Options),
	) (*mailmanager.ListRelaysOutput, error)
	DeleteRelay(ctx context.Context,
		params *mailmanager.DeleteRelayInput, optFns ...func(*mailmanager.Options),
	) (*mailmanager.DeleteRelayOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     MailManagerRelayResource,
		Scope:    nuke.Account,
		Resource: &MailManagerRelay{},
		Lister:   &MailManagerRelayLister{},
	})
}

type MailManagerRelayLister struct {
	mockSvc MailManagerRelayClient
}

func (l *MailManagerRelayLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc MailManagerRelayClient
	if l.mockSvc != nil {
		svc = l.mockSvc
	} else {
		svc = mailmanager.NewFromConfig(*opts.Config)
	}

	var resources []resource.Resource

	paginator := mailmanager.NewListRelaysPaginator(svc, &mailmanager.ListRelaysInput{
		PageSize: aws.Int32(50),
	})

	for paginator.HasMorePages() {
		resp, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for i := range resp.Relays {
			item := &resp.Relays[i]
			newResource := &MailManagerRelay{
				svc:            svc,
				ID:             item.RelayId,
				Name:           item.RelayName,
				LastModifiedAt: item.LastModifiedTimestamp,
			}

			resources = append(resources, newResource)
		}
	}

	return resources, nil
}

type MailManagerRelay struct {
	svc            MailManagerRelayClient
	ID             *string
	Name           *string
	LastModifiedAt *time.Time
}

func (r *MailManagerRelay) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteRelay(ctx, &mailmanager.DeleteRelayInput{
		RelayId: r.ID,
	})
	return err
}

// DependsOn returns the resource types that must be removed before this one.
func (r *MailManagerRelay) DependsOn() []string {
	return []string{
		MailManagerRuleSetResource,
	}
}

func (r *MailManagerRelay) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *MailManagerRelay) String() string {
	return ptr.ToString(r.Name)
}
