package resources

import (
	"context"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/ivs"

	"github.com/ekristen/libnuke/pkg/registry"
	"github.com/ekristen/libnuke/pkg/resource"
	"github.com/ekristen/libnuke/pkg/types"

	"github.com/ekristen/aws-nuke/v3/pkg/nuke"
)

const IVSStreamKeyResource = "IVSStreamKey"

// IVSStreamKeyClient is the subset of the Amazon IVS API used by the stream key lister and resource.
type IVSStreamKeyClient interface {
	ListChannels(ctx context.Context, params *ivs.ListChannelsInput,
		optFns ...func(*ivs.Options)) (*ivs.ListChannelsOutput, error)
	ListStreamKeys(ctx context.Context, params *ivs.ListStreamKeysInput,
		optFns ...func(*ivs.Options)) (*ivs.ListStreamKeysOutput, error)
	DeleteStreamKey(ctx context.Context, params *ivs.DeleteStreamKeyInput,
		optFns ...func(*ivs.Options)) (*ivs.DeleteStreamKeyOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     IVSStreamKeyResource,
		Scope:    nuke.Account,
		Resource: &IVSStreamKey{},
		Lister:   &IVSStreamKeyLister{},
	})
}

type IVSStreamKeyLister struct {
	mockSvc IVSStreamKeyClient
}

// List returns the stream keys of every channel. The stream key API requires a channel ARN, so the
// channels are listed first.
func (l *IVSStreamKeyLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc IVSStreamKeyClient
	if l.mockSvc != nil {
		svc = l.mockSvc
	} else {
		svc = ivs.NewFromConfig(*opts.Config)
	}

	var resources []resource.Resource

	channelPaginator := ivs.NewListChannelsPaginator(svc, &ivs.ListChannelsInput{
		MaxResults: aws.Int32(100),
	})

	for channelPaginator.HasMorePages() {
		channelResp, err := channelPaginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for i := range channelResp.Channels {
			channel := &channelResp.Channels[i]
			paginator := ivs.NewListStreamKeysPaginator(svc, &ivs.ListStreamKeysInput{
				ChannelArn: channel.Arn,
				MaxResults: aws.Int32(50),
			})

			for paginator.HasMorePages() {
				resp, err := paginator.NextPage(ctx)
				if err != nil {
					return nil, err
				}

				for j := range resp.StreamKeys {
					key := &resp.StreamKeys[j]
					resources = append(resources, &IVSStreamKey{
						svc:        svc,
						ARN:        key.Arn,
						ChannelARN: key.ChannelArn,
						Tags:       key.Tags,
					})
				}
			}
		}
	}

	return resources, nil
}

type IVSStreamKey struct {
	svc        IVSStreamKeyClient
	ARN        *string
	ChannelARN *string
	Tags       map[string]string
}

func (r *IVSStreamKey) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteStreamKey(ctx, &ivs.DeleteStreamKeyInput{
		Arn: r.ARN,
	})
	return err
}

func (r *IVSStreamKey) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *IVSStreamKey) String() string {
	return *r.ARN
}
