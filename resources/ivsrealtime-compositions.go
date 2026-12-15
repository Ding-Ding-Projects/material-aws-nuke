package resources

import (
	"context"
	"fmt"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/ivsrealtime"
	ivsrealtimetypes "github.com/aws/aws-sdk-go-v2/service/ivsrealtime/types"

	"github.com/ekristen/libnuke/pkg/registry"
	"github.com/ekristen/libnuke/pkg/resource"
	"github.com/ekristen/libnuke/pkg/types"

	"github.com/ekristen/aws-nuke/v3/pkg/nuke"
)

const IVSRealTimeCompositionResource = "IVSRealTimeComposition"

// IVSRealTimeCompositionClient is the subset of the Amazon IVS Real-Time Streaming API used by the composition lister and resource.
type IVSRealTimeCompositionClient interface {
	ListCompositions(ctx context.Context, params *ivsrealtime.ListCompositionsInput,
		optFns ...func(*ivsrealtime.Options)) (*ivsrealtime.ListCompositionsOutput, error)
	StopComposition(ctx context.Context, params *ivsrealtime.StopCompositionInput,
		optFns ...func(*ivsrealtime.Options)) (*ivsrealtime.StopCompositionOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     IVSRealTimeCompositionResource,
		Scope:    nuke.Account,
		Resource: &IVSRealTimeComposition{},
		Lister:   &IVSRealTimeCompositionLister{},
	})
}

type IVSRealTimeCompositionLister struct {
	mockSvc IVSRealTimeCompositionClient
}

func (l *IVSRealTimeCompositionLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc IVSRealTimeCompositionClient
	if l.mockSvc != nil {
		svc = l.mockSvc
	} else {
		svc = ivsrealtime.NewFromConfig(*opts.Config)
	}

	var resources []resource.Resource

	paginator := ivsrealtime.NewListCompositionsPaginator(svc, &ivsrealtime.ListCompositionsInput{
		MaxResults: aws.Int32(100),
	})

	for paginator.HasMorePages() {
		resp, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for _, item := range resp.Compositions {
			resources = append(resources, &IVSRealTimeComposition{
				svc:       svc,
				ARN:       item.Arn,
				StageARN:  item.StageArn,
				State:     string(item.State),
				StartTime: item.StartTime,
				Tags:      item.Tags,
			})
		}
	}

	return resources, nil
}

type IVSRealTimeComposition struct {
	svc       IVSRealTimeCompositionClient
	ARN       *string
	StageARN  *string
	State     string
	StartTime *time.Time
	Tags      map[string]string
}

func (r *IVSRealTimeComposition) Filter() error {
	if r.State == string(ivsrealtimetypes.CompositionStateStopping) || r.State == string(ivsrealtimetypes.CompositionStateStopped) {
		return fmt.Errorf("already stopping")
	}
	return nil
}

// Remove stops the composition, which also deletes it.
func (r *IVSRealTimeComposition) Remove(ctx context.Context) error {
	_, err := r.svc.StopComposition(ctx, &ivsrealtime.StopCompositionInput{
		Arn: r.ARN,
	})
	return err
}

func (r *IVSRealTimeComposition) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *IVSRealTimeComposition) String() string {
	return *r.ARN
}
