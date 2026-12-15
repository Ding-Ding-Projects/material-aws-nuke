package resources

import (
	"context"
	"fmt"

	"github.com/gotidy/ptr"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/mediaconnect"
	mediaconnecttypes "github.com/aws/aws-sdk-go-v2/service/mediaconnect/types"

	"github.com/ekristen/libnuke/pkg/registry"
	"github.com/ekristen/libnuke/pkg/resource"
	"github.com/ekristen/libnuke/pkg/types"

	"github.com/ekristen/aws-nuke/v3/pkg/nuke"
)

const MediaConnectFlowResource = "MediaConnectFlow"

// MediaConnectFlowClient is the interface for the mediaconnect operations
// that the MediaConnectFlow lister and resource use. It exists so the List and Remove paths
// can be exercised with a mock.
type MediaConnectFlowClient interface {
	ListFlows(ctx context.Context,
		params *mediaconnect.ListFlowsInput, optFns ...func(*mediaconnect.Options),
	) (*mediaconnect.ListFlowsOutput, error)
	ListTagsForResource(ctx context.Context,
		params *mediaconnect.ListTagsForResourceInput, optFns ...func(*mediaconnect.Options),
	) (*mediaconnect.ListTagsForResourceOutput, error)
	DeleteFlow(ctx context.Context,
		params *mediaconnect.DeleteFlowInput, optFns ...func(*mediaconnect.Options),
	) (*mediaconnect.DeleteFlowOutput, error)
	StopFlow(ctx context.Context,
		params *mediaconnect.StopFlowInput, optFns ...func(*mediaconnect.Options),
	) (*mediaconnect.StopFlowOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     MediaConnectFlowResource,
		Scope:    nuke.Account,
		Resource: &MediaConnectFlow{},
		Lister:   &MediaConnectFlowLister{},
	})
}

type MediaConnectFlowLister struct {
	mockSvc MediaConnectFlowClient
}

func (l *MediaConnectFlowLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc MediaConnectFlowClient
	if l.mockSvc != nil {
		svc = l.mockSvc
	} else {
		svc = mediaconnect.NewFromConfig(*opts.Config)
	}

	var resources []resource.Resource

	paginator := mediaconnect.NewListFlowsPaginator(svc, &mediaconnect.ListFlowsInput{
		MaxResults: aws.Int32(100),
	})

	for paginator.HasMorePages() {
		resp, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for i := range resp.Flows {
			item := &resp.Flows[i]
			newResource := &MediaConnectFlow{
				svc:              svc,
				ARN:              item.FlowArn,
				Name:             item.Name,
				Status:           string(item.Status),
				SourceType:       string(item.SourceType),
				AvailabilityZone: item.AvailabilityZone,
				Description:      item.Description,
			}

			if newResource.ARN != nil {
				tagsResp, err := svc.ListTagsForResource(ctx, &mediaconnect.ListTagsForResourceInput{
					ResourceArn: newResource.ARN,
				})
				if err != nil {
					opts.Logger.WithError(err).Warnf("unable to fetch tags for MediaConnectFlow: %s", *newResource.ARN)
				} else {
					newResource.Tags = tagsResp.Tags
				}
			}

			resources = append(resources, newResource)
		}
	}

	return resources, nil
}

type MediaConnectFlow struct {
	svc              MediaConnectFlowClient
	ARN              *string
	Name             *string
	Status           string
	SourceType       string
	AvailabilityZone *string
	Description      *string
	Tags             map[string]string
	stopRequested    bool
}

func (r *MediaConnectFlow) Filter() error {
	if r.Status == string(mediaconnecttypes.StatusDeleting) {
		return fmt.Errorf("flow is already being deleted")
	}

	return nil
}

func (r *MediaConnectFlow) Remove(ctx context.Context) error {
	if !r.stopRequested && flowNeedsStop(r.Status) {
		if _, err := r.svc.StopFlow(ctx, &mediaconnect.StopFlowInput{
			FlowArn: r.ARN,
		}); err != nil {
			return err
		}
		// Stopping is asynchronous. DeleteFlow fails until the flow reaches STANDBY, and
		// aws-nuke retries the removal, so the stop request is only sent once.
		r.stopRequested = true
	}

	_, err := r.svc.DeleteFlow(ctx, &mediaconnect.DeleteFlowInput{
		FlowArn: r.ARN,
	})
	return err
}

func (r *MediaConnectFlow) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *MediaConnectFlow) String() string {
	return ptr.ToString(r.Name)
}

// flowNeedsStop reports whether a flow in the given status must be stopped before it can be deleted.
func flowNeedsStop(status string) bool {
	switch mediaconnecttypes.Status(status) {
	case mediaconnecttypes.StatusActive, mediaconnecttypes.StatusStarting, mediaconnecttypes.StatusUpdating:
		return true
	default:
		return false
	}
}
