package resources

import (
	"context"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/ivsrealtime"

	"github.com/ekristen/libnuke/pkg/registry"
	"github.com/ekristen/libnuke/pkg/resource"
	"github.com/ekristen/libnuke/pkg/types"

	"github.com/ekristen/aws-nuke/v3/pkg/nuke"
)

const IVSRealTimeStageResource = "IVSRealTimeStage"

// IVSRealTimeStageClient is the subset of the Amazon IVS Real-Time Streaming API used by the stage lister and resource.
type IVSRealTimeStageClient interface {
	ListStages(ctx context.Context, params *ivsrealtime.ListStagesInput,
		optFns ...func(*ivsrealtime.Options)) (*ivsrealtime.ListStagesOutput, error)
	DeleteStage(ctx context.Context, params *ivsrealtime.DeleteStageInput,
		optFns ...func(*ivsrealtime.Options)) (*ivsrealtime.DeleteStageOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     IVSRealTimeStageResource,
		Scope:    nuke.Account,
		Resource: &IVSRealTimeStage{},
		Lister:   &IVSRealTimeStageLister{},
		// Stop the compositions that broadcast a stage before the stage itself.
		DependsOn: []string{
			IVSRealTimeCompositionResource,
		},
	})
}

type IVSRealTimeStageLister struct {
	mockSvc IVSRealTimeStageClient
}

func (l *IVSRealTimeStageLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc IVSRealTimeStageClient
	if l.mockSvc != nil {
		svc = l.mockSvc
	} else {
		svc = ivsrealtime.NewFromConfig(*opts.Config)
	}

	var resources []resource.Resource

	paginator := ivsrealtime.NewListStagesPaginator(svc, &ivsrealtime.ListStagesInput{
		MaxResults: aws.Int32(100),
	})

	for paginator.HasMorePages() {
		resp, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for _, item := range resp.Stages {
			resources = append(resources, &IVSRealTimeStage{
				svc:             svc,
				ARN:             item.Arn,
				Name:            item.Name,
				ActiveSessionID: item.ActiveSessionId,
				Tags:            item.Tags,
			})
		}
	}

	return resources, nil
}

type IVSRealTimeStage struct {
	svc             IVSRealTimeStageClient
	ARN             *string
	Name            *string
	ActiveSessionID *string
	Tags            map[string]string
}

// Remove shuts the stage down, disconnecting every participant, and deletes it.
func (r *IVSRealTimeStage) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteStage(ctx, &ivsrealtime.DeleteStageInput{
		Arn: r.ARN,
	})
	return err
}

func (r *IVSRealTimeStage) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *IVSRealTimeStage) String() string {
	if r.Name != nil && *r.Name != "" {
		return *r.Name
	}
	return *r.ARN
}
