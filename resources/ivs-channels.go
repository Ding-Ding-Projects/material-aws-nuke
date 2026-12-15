package resources

import (
	"context"
	"errors"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/ivs"
	ivstypes "github.com/aws/aws-sdk-go-v2/service/ivs/types"

	"github.com/ekristen/libnuke/pkg/registry"
	"github.com/ekristen/libnuke/pkg/resource"
	"github.com/ekristen/libnuke/pkg/types"

	"github.com/ekristen/aws-nuke/v3/pkg/nuke"
)

const IVSChannelResource = "IVSChannel"

// IVSChannelClient is the subset of the Amazon IVS API used by the channel lister and resource.
type IVSChannelClient interface {
	StopStream(ctx context.Context, params *ivs.StopStreamInput,
		optFns ...func(*ivs.Options)) (*ivs.StopStreamOutput, error)
	ListChannels(ctx context.Context, params *ivs.ListChannelsInput,
		optFns ...func(*ivs.Options)) (*ivs.ListChannelsOutput, error)
	DeleteChannel(ctx context.Context, params *ivs.DeleteChannelInput,
		optFns ...func(*ivs.Options)) (*ivs.DeleteChannelOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     IVSChannelResource,
		Scope:    nuke.Account,
		Resource: &IVSChannel{},
		Lister:   &IVSChannelLister{},
		// Deleting a channel also deletes its stream keys; removing them first keeps both lists in step.
		DependsOn: []string{
			IVSStreamKeyResource,
		},
	})
}

type IVSChannelLister struct {
	mockSvc IVSChannelClient
}

func (l *IVSChannelLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc IVSChannelClient
	if l.mockSvc != nil {
		svc = l.mockSvc
	} else {
		svc = ivs.NewFromConfig(*opts.Config)
	}

	var resources []resource.Resource

	paginator := ivs.NewListChannelsPaginator(svc, &ivs.ListChannelsInput{
		MaxResults: aws.Int32(100),
	})

	for paginator.HasMorePages() {
		resp, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for i := range resp.Channels {
			item := &resp.Channels[i]
			resources = append(resources, &IVSChannel{
				svc:                       svc,
				ARN:                       item.Arn,
				Name:                      item.Name,
				Type:                      string(item.Type),
				LatencyMode:               string(item.LatencyMode),
				RecordingConfigurationARN: item.RecordingConfigurationArn,
				Tags:                      item.Tags,
			})
		}
	}

	return resources, nil
}

type IVSChannel struct {
	svc                       IVSChannelClient
	ARN                       *string
	Name                      *string
	Type                      string
	LatencyMode               string
	RecordingConfigurationARN *string
	Tags                      map[string]string
}

// Remove stops any live stream on the channel and then deletes it. A channel that is still
// ending its stream rejects the delete with a conflict, and the removal is retried.
func (r *IVSChannel) Remove(ctx context.Context) error {
	if _, err := r.svc.StopStream(ctx, &ivs.StopStreamInput{
		ChannelArn: r.ARN,
	}); err != nil {
		var notBroadcasting *ivstypes.ChannelNotBroadcasting
		if !errors.As(err, &notBroadcasting) {
			return err
		}
	}

	_, err := r.svc.DeleteChannel(ctx, &ivs.DeleteChannelInput{
		Arn: r.ARN,
	})
	return err
}

func (r *IVSChannel) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *IVSChannel) String() string {
	if r.Name != nil && *r.Name != "" {
		return *r.Name
	}
	return *r.ARN
}
