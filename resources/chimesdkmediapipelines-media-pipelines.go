package resources

import (
	"context"

	"github.com/aws/aws-sdk-go-v2/service/chimesdkmediapipelines"

	"github.com/ekristen/libnuke/pkg/registry"
	"github.com/ekristen/libnuke/pkg/resource"
	"github.com/ekristen/libnuke/pkg/types"

	"github.com/ekristen/aws-nuke/v3/pkg/nuke"
)

const ChimeSDKMediaPipelineResource = "ChimeSDKMediaPipeline"

// ChimeSDKMediaPipelineClient is the subset of the Chime SDK Media Pipelines API used by the media pipeline lister and resource,
// so both can be exercised with a mock.
type ChimeSDKMediaPipelineClient interface {
	ListMediaPipelines(ctx context.Context, params *chimesdkmediapipelines.ListMediaPipelinesInput,
		optFns ...func(*chimesdkmediapipelines.Options)) (*chimesdkmediapipelines.ListMediaPipelinesOutput, error)
	DeleteMediaPipeline(ctx context.Context, params *chimesdkmediapipelines.DeleteMediaPipelineInput,
		optFns ...func(*chimesdkmediapipelines.Options)) (*chimesdkmediapipelines.DeleteMediaPipelineOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     ChimeSDKMediaPipelineResource,
		Scope:    nuke.Account,
		Resource: &ChimeSDKMediaPipeline{},
		Lister:   &ChimeSDKMediaPipelineLister{},
	})
}

// ChimeSDKMediaPipelineLister lists media pipelines of every kind (capture,
// concatenation, live connector, insights and stream pipelines).
type ChimeSDKMediaPipelineLister struct {
	mockSvc ChimeSDKMediaPipelineClient
}

func (l *ChimeSDKMediaPipelineLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc ChimeSDKMediaPipelineClient
	if l.mockSvc != nil {
		svc = l.mockSvc
	} else {
		svc = chimesdkmediapipelines.NewFromConfig(*opts.Config)
	}

	var resources []resource.Resource

	paginator := chimesdkmediapipelines.NewListMediaPipelinesPaginator(svc, &chimesdkmediapipelines.ListMediaPipelinesInput{})

	for paginator.HasMorePages() {
		resp, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for i := range resp.MediaPipelines {
			item := &resp.MediaPipelines[i]
			resources = append(resources, &ChimeSDKMediaPipeline{
				svc: svc,
				ID:  item.MediaPipelineId,
				ARN: item.MediaPipelineArn,
			})
		}
	}

	return resources, nil
}

type ChimeSDKMediaPipeline struct {
	svc ChimeSDKMediaPipelineClient
	ID  *string
	ARN *string
}

func (r *ChimeSDKMediaPipeline) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteMediaPipeline(ctx, &chimesdkmediapipelines.DeleteMediaPipelineInput{
		MediaPipelineId: r.ID,
	})
	return err
}

func (r *ChimeSDKMediaPipeline) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *ChimeSDKMediaPipeline) String() string {
	return *r.ID
}
