package resources

import (
	"context"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/securitylake"

	"github.com/ekristen/libnuke/pkg/registry"
	"github.com/ekristen/libnuke/pkg/resource"
	"github.com/ekristen/libnuke/pkg/types"

	"github.com/ekristen/aws-nuke/v3/pkg/nuke"
)

const SecurityLakeSubscriberResource = "SecurityLakeSubscriber"

func init() {
	registry.Register(&registry.Registration{
		Name:     SecurityLakeSubscriberResource,
		Scope:    nuke.Account,
		Resource: &SecurityLakeSubscriber{},
		Lister:   &SecurityLakeSubscriberLister{},
	})
}

type SecurityLakeSubscriberLister struct {
	mockSvc SecurityLakeClient
}

func (l *SecurityLakeSubscriberLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)
	svc := newSecurityLakeClient(l.mockSvc, opts)

	var resources []resource.Resource

	paginator := securitylake.NewListSubscribersPaginator(svc, &securitylake.ListSubscribersInput{
		MaxResults: aws.Int32(100),
	})

	for paginator.HasMorePages() {
		resp, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for i := range resp.Subscribers {
			subscriber := &resp.Subscribers[i]
			resources = append(resources, &SecurityLakeSubscriber{
				svc:       svc,
				ID:        subscriber.SubscriberId,
				ARN:       subscriber.SubscriberArn,
				Name:      subscriber.SubscriberName,
				Status:    string(subscriber.SubscriberStatus),
				CreatedAt: subscriber.CreatedAt,
			})
		}
	}

	return resources, nil
}

type SecurityLakeSubscriber struct {
	svc       SecurityLakeClient
	ID        *string
	ARN       *string
	Name      *string
	Status    string
	CreatedAt *time.Time
}

func (r *SecurityLakeSubscriber) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteSubscriber(ctx, &securitylake.DeleteSubscriberInput{
		SubscriberId: r.ID,
	})
	return err
}

func (r *SecurityLakeSubscriber) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *SecurityLakeSubscriber) String() string {
	return *r.Name
}
