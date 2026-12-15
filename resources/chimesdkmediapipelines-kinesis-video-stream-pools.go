package resources

import (
	"context"

	"github.com/aws/aws-sdk-go-v2/service/chimesdkmediapipelines"

	"github.com/ekristen/libnuke/pkg/registry"
	"github.com/ekristen/libnuke/pkg/resource"
	"github.com/ekristen/libnuke/pkg/types"

	"github.com/ekristen/aws-nuke/v3/pkg/nuke"
)

const ChimeSDKMediaPipelineKinesisVideoStreamPoolResource = "ChimeSDKMediaPipelineKinesisVideoStreamPool"

// ChimeSDKMediaPipelineKinesisVideoStreamPoolClient is the subset of the Chime SDK Media Pipelines API
// used by the Kinesis Video Stream pool lister and resource, so both can be exercised with a mock.
type ChimeSDKMediaPipelineKinesisVideoStreamPoolClient interface {
	ListMediaPipelineKinesisVideoStreamPools(ctx context.Context,
		params *chimesdkmediapipelines.ListMediaPipelineKinesisVideoStreamPoolsInput,
		optFns ...func(*chimesdkmediapipelines.Options)) (*chimesdkmediapipelines.ListMediaPipelineKinesisVideoStreamPoolsOutput, error)
	DeleteMediaPipelineKinesisVideoStreamPool(ctx context.Context,
		params *chimesdkmediapipelines.DeleteMediaPipelineKinesisVideoStreamPoolInput,
		optFns ...func(*chimesdkmediapipelines.Options)) (*chimesdkmediapipelines.DeleteMediaPipelineKinesisVideoStreamPoolOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     ChimeSDKMediaPipelineKinesisVideoStreamPoolResource,
		Scope:    nuke.Account,
		Resource: &ChimeSDKMediaPipelineKinesisVideoStreamPool{},
		Lister:   &ChimeSDKMediaPipelineKinesisVideoStreamPoolLister{},
		// A pool cannot be deleted while a media pipeline still streams through it.
		DependsOn: []string{
			ChimeSDKMediaPipelineResource,
		},
	})
}

type ChimeSDKMediaPipelineKinesisVideoStreamPoolLister struct {
	mockSvc ChimeSDKMediaPipelineKinesisVideoStreamPoolClient
}

func (l *ChimeSDKMediaPipelineKinesisVideoStreamPoolLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc ChimeSDKMediaPipelineKinesisVideoStreamPoolClient
	if l.mockSvc != nil {
		svc = l.mockSvc
	} else {
		svc = chimesdkmediapipelines.NewFromConfig(*opts.Config)
	}

	var resources []resource.Resource

	paginator := chimesdkmediapipelines.NewListMediaPipelineKinesisVideoStreamPoolsPaginator(svc,
		&chimesdkmediapipelines.ListMediaPipelineKinesisVideoStreamPoolsInput{})

	for paginator.HasMorePages() {
		resp, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for i := range resp.KinesisVideoStreamPools {
			item := &resp.KinesisVideoStreamPools[i]
			resources = append(resources, &ChimeSDKMediaPipelineKinesisVideoStreamPool{
				svc:  svc,
				ID:   item.PoolId,
				ARN:  item.PoolArn,
				Name: item.PoolName,
			})
		}
	}

	return resources, nil
}

type ChimeSDKMediaPipelineKinesisVideoStreamPool struct {
	svc  ChimeSDKMediaPipelineKinesisVideoStreamPoolClient
	ID   *string
	ARN  *string
	Name *string
}

func (r *ChimeSDKMediaPipelineKinesisVideoStreamPool) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteMediaPipelineKinesisVideoStreamPool(ctx, &chimesdkmediapipelines.DeleteMediaPipelineKinesisVideoStreamPoolInput{
		Identifier: r.ID,
	})
	return err
}

func (r *ChimeSDKMediaPipelineKinesisVideoStreamPool) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *ChimeSDKMediaPipelineKinesisVideoStreamPool) String() string {
	return *r.Name
}
