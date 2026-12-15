package resources

import (
	"context"

	"github.com/aws/aws-sdk-go-v2/service/devopsguru"

	"github.com/ekristen/libnuke/pkg/registry"
	"github.com/ekristen/libnuke/pkg/resource"
	"github.com/ekristen/libnuke/pkg/types"

	"github.com/ekristen/aws-nuke/v3/pkg/nuke"
)

const DevOpsGuruNotificationChannelResource = "DevOpsGuruNotificationChannel"

// DevOpsGuruNotificationChannelClient is the subset of the DevOps Guru API used by the notification
// channel lister and resource, so both can be exercised with a mock.
type DevOpsGuruNotificationChannelClient interface {
	ListNotificationChannels(ctx context.Context, params *devopsguru.ListNotificationChannelsInput,
		optFns ...func(*devopsguru.Options)) (*devopsguru.ListNotificationChannelsOutput, error)
	RemoveNotificationChannel(ctx context.Context, params *devopsguru.RemoveNotificationChannelInput,
		optFns ...func(*devopsguru.Options)) (*devopsguru.RemoveNotificationChannelOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     DevOpsGuruNotificationChannelResource,
		Scope:    nuke.Account,
		Resource: &DevOpsGuruNotificationChannel{},
		Lister:   &DevOpsGuruNotificationChannelLister{},
	})
}

type DevOpsGuruNotificationChannelLister struct {
	mockSvc DevOpsGuruNotificationChannelClient
}

func (l *DevOpsGuruNotificationChannelLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc DevOpsGuruNotificationChannelClient
	if l.mockSvc != nil {
		svc = l.mockSvc
	} else {
		svc = devopsguru.NewFromConfig(*opts.Config)
	}

	var resources []resource.Resource

	paginator := devopsguru.NewListNotificationChannelsPaginator(svc, &devopsguru.ListNotificationChannelsInput{})

	for paginator.HasMorePages() {
		resp, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for i := range resp.Channels {
			channel := &resp.Channels[i]

			var topicArn *string
			if channel.Config != nil && channel.Config.Sns != nil {
				topicArn = channel.Config.Sns.TopicArn
			}

			resources = append(resources, &DevOpsGuruNotificationChannel{
				svc:         svc,
				ID:          channel.Id,
				SnsTopicArn: topicArn,
			})
		}
	}

	return resources, nil
}

type DevOpsGuruNotificationChannel struct {
	svc         DevOpsGuruNotificationChannelClient
	ID          *string
	SnsTopicArn *string
}

func (r *DevOpsGuruNotificationChannel) Remove(ctx context.Context) error {
	_, err := r.svc.RemoveNotificationChannel(ctx, &devopsguru.RemoveNotificationChannelInput{
		Id: r.ID,
	})
	return err
}

func (r *DevOpsGuruNotificationChannel) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *DevOpsGuruNotificationChannel) String() string {
	return *r.ID
}
