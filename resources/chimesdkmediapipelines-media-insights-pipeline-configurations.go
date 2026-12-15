package resources

import (
	"context"

	"github.com/aws/aws-sdk-go-v2/service/chimesdkmediapipelines"

	"github.com/ekristen/libnuke/pkg/registry"
	"github.com/ekristen/libnuke/pkg/resource"
	"github.com/ekristen/libnuke/pkg/types"

	"github.com/ekristen/aws-nuke/v3/pkg/nuke"
)

const ChimeSDKMediaInsightsPipelineConfigurationResource = "ChimeSDKMediaInsightsPipelineConfiguration"

// ChimeSDKMediaInsightsPipelineConfigurationClient is the subset of the Chime SDK Media Pipelines API
// used by the media insights pipeline configuration lister and resource, so both can be exercised with a mock.
type ChimeSDKMediaInsightsPipelineConfigurationClient interface {
	ListMediaInsightsPipelineConfigurations(ctx context.Context,
		params *chimesdkmediapipelines.ListMediaInsightsPipelineConfigurationsInput,
		optFns ...func(*chimesdkmediapipelines.Options)) (*chimesdkmediapipelines.ListMediaInsightsPipelineConfigurationsOutput, error)
	DeleteMediaInsightsPipelineConfiguration(ctx context.Context,
		params *chimesdkmediapipelines.DeleteMediaInsightsPipelineConfigurationInput,
		optFns ...func(*chimesdkmediapipelines.Options)) (*chimesdkmediapipelines.DeleteMediaInsightsPipelineConfigurationOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     ChimeSDKMediaInsightsPipelineConfigurationResource,
		Scope:    nuke.Account,
		Resource: &ChimeSDKMediaInsightsPipelineConfiguration{},
		Lister:   &ChimeSDKMediaInsightsPipelineConfigurationLister{},
		// A configuration cannot be deleted while a media insights pipeline still uses it.
		DependsOn: []string{
			ChimeSDKMediaPipelineResource,
		},
	})
}

type ChimeSDKMediaInsightsPipelineConfigurationLister struct {
	mockSvc ChimeSDKMediaInsightsPipelineConfigurationClient
}

func (l *ChimeSDKMediaInsightsPipelineConfigurationLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc ChimeSDKMediaInsightsPipelineConfigurationClient
	if l.mockSvc != nil {
		svc = l.mockSvc
	} else {
		svc = chimesdkmediapipelines.NewFromConfig(*opts.Config)
	}

	var resources []resource.Resource

	paginator := chimesdkmediapipelines.NewListMediaInsightsPipelineConfigurationsPaginator(svc,
		&chimesdkmediapipelines.ListMediaInsightsPipelineConfigurationsInput{})

	for paginator.HasMorePages() {
		resp, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for i := range resp.MediaInsightsPipelineConfigurations {
			item := &resp.MediaInsightsPipelineConfigurations[i]
			resources = append(resources, &ChimeSDKMediaInsightsPipelineConfiguration{
				svc:  svc,
				ID:   item.MediaInsightsPipelineConfigurationId,
				ARN:  item.MediaInsightsPipelineConfigurationArn,
				Name: item.MediaInsightsPipelineConfigurationName,
			})
		}
	}

	return resources, nil
}

type ChimeSDKMediaInsightsPipelineConfiguration struct {
	svc  ChimeSDKMediaInsightsPipelineConfigurationClient
	ID   *string
	ARN  *string
	Name *string
}

func (r *ChimeSDKMediaInsightsPipelineConfiguration) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteMediaInsightsPipelineConfiguration(ctx, &chimesdkmediapipelines.DeleteMediaInsightsPipelineConfigurationInput{
		Identifier: r.ID,
	})
	return err
}

func (r *ChimeSDKMediaInsightsPipelineConfiguration) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *ChimeSDKMediaInsightsPipelineConfiguration) String() string {
	return *r.Name
}
