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

const IVSPlaybackKeyPairResource = "IVSPlaybackKeyPair"

// IVSPlaybackKeyPairClient is the subset of the Amazon IVS API used by the playback key pair lister and resource.
type IVSPlaybackKeyPairClient interface {
	ListPlaybackKeyPairs(ctx context.Context, params *ivs.ListPlaybackKeyPairsInput,
		optFns ...func(*ivs.Options)) (*ivs.ListPlaybackKeyPairsOutput, error)
	DeletePlaybackKeyPair(ctx context.Context, params *ivs.DeletePlaybackKeyPairInput,
		optFns ...func(*ivs.Options)) (*ivs.DeletePlaybackKeyPairOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     IVSPlaybackKeyPairResource,
		Scope:    nuke.Account,
		Resource: &IVSPlaybackKeyPair{},
		Lister:   &IVSPlaybackKeyPairLister{},
	})
}

type IVSPlaybackKeyPairLister struct {
	mockSvc IVSPlaybackKeyPairClient
}

func (l *IVSPlaybackKeyPairLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc IVSPlaybackKeyPairClient
	if l.mockSvc != nil {
		svc = l.mockSvc
	} else {
		svc = ivs.NewFromConfig(*opts.Config)
	}

	var resources []resource.Resource

	paginator := ivs.NewListPlaybackKeyPairsPaginator(svc, &ivs.ListPlaybackKeyPairsInput{
		MaxResults: aws.Int32(50),
	})

	for paginator.HasMorePages() {
		resp, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for _, item := range resp.KeyPairs {
			resources = append(resources, &IVSPlaybackKeyPair{
				svc:  svc,
				ARN:  item.Arn,
				Name: item.Name,
				Tags: item.Tags,
			})
		}
	}

	return resources, nil
}

type IVSPlaybackKeyPair struct {
	svc  IVSPlaybackKeyPairClient
	ARN  *string
	Name *string
	Tags map[string]string
}

func (r *IVSPlaybackKeyPair) Remove(ctx context.Context) error {
	_, err := r.svc.DeletePlaybackKeyPair(ctx, &ivs.DeletePlaybackKeyPairInput{
		Arn: r.ARN,
	})
	return err
}

func (r *IVSPlaybackKeyPair) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *IVSPlaybackKeyPair) String() string {
	if r.Name != nil && *r.Name != "" {
		return *r.Name
	}
	return *r.ARN
}
