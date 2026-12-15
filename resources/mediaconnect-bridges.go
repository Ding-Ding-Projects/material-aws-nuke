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

const MediaConnectBridgeResource = "MediaConnectBridge"

// MediaConnectBridgeClient is the interface for the mediaconnect operations
// that the MediaConnectBridge lister and resource use. It exists so the List and Remove paths
// can be exercised with a mock.
type MediaConnectBridgeClient interface {
	ListBridges(ctx context.Context,
		params *mediaconnect.ListBridgesInput, optFns ...func(*mediaconnect.Options),
	) (*mediaconnect.ListBridgesOutput, error)
	ListTagsForResource(ctx context.Context,
		params *mediaconnect.ListTagsForResourceInput, optFns ...func(*mediaconnect.Options),
	) (*mediaconnect.ListTagsForResourceOutput, error)
	DeleteBridge(ctx context.Context,
		params *mediaconnect.DeleteBridgeInput, optFns ...func(*mediaconnect.Options),
	) (*mediaconnect.DeleteBridgeOutput, error)
	UpdateBridgeState(ctx context.Context,
		params *mediaconnect.UpdateBridgeStateInput, optFns ...func(*mediaconnect.Options),
	) (*mediaconnect.UpdateBridgeStateOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     MediaConnectBridgeResource,
		Scope:    nuke.Account,
		Resource: &MediaConnectBridge{},
		Lister:   &MediaConnectBridgeLister{},
	})
}

type MediaConnectBridgeLister struct {
	mockSvc MediaConnectBridgeClient
}

func (l *MediaConnectBridgeLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc MediaConnectBridgeClient
	if l.mockSvc != nil {
		svc = l.mockSvc
	} else {
		svc = mediaconnect.NewFromConfig(*opts.Config)
	}

	var resources []resource.Resource

	paginator := mediaconnect.NewListBridgesPaginator(svc, &mediaconnect.ListBridgesInput{
		MaxResults: aws.Int32(100),
	})

	for paginator.HasMorePages() {
		resp, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for i := range resp.Bridges {
			item := &resp.Bridges[i]
			newResource := &MediaConnectBridge{
				svc:          svc,
				ARN:          item.BridgeArn,
				Name:         item.Name,
				State:        string(item.BridgeState),
				BridgeType:   item.BridgeType,
				PlacementARN: item.PlacementArn,
			}

			if newResource.ARN != nil {
				tagsResp, err := svc.ListTagsForResource(ctx, &mediaconnect.ListTagsForResourceInput{
					ResourceArn: newResource.ARN,
				})
				if err != nil {
					opts.Logger.WithError(err).Warnf("unable to fetch tags for MediaConnectBridge: %s", *newResource.ARN)
				} else {
					newResource.Tags = tagsResp.Tags
				}
			}

			resources = append(resources, newResource)
		}
	}

	return resources, nil
}

type MediaConnectBridge struct {
	svc           MediaConnectBridgeClient
	ARN           *string
	Name          *string
	State         string
	BridgeType    *string
	PlacementARN  *string
	Tags          map[string]string
	stopRequested bool
}

func (r *MediaConnectBridge) Filter() error {
	if r.State == string(mediaconnecttypes.BridgeStateDeleting) ||
		r.State == string(mediaconnecttypes.BridgeStateDeleted) {
		return fmt.Errorf("bridge is already being deleted")
	}

	return nil
}

func (r *MediaConnectBridge) Remove(ctx context.Context) error {
	if !r.stopRequested && bridgeNeedsStop(r.State) {
		if _, err := r.svc.UpdateBridgeState(ctx, &mediaconnect.UpdateBridgeStateInput{
			BridgeArn:    r.ARN,
			DesiredState: mediaconnecttypes.DesiredStateStandby,
		}); err != nil {
			return err
		}
		// Stopping is asynchronous. DeleteBridge fails until the bridge reaches STANDBY, and
		// aws-nuke retries the removal, so the stop request is only sent once.
		r.stopRequested = true
	}

	_, err := r.svc.DeleteBridge(ctx, &mediaconnect.DeleteBridgeInput{
		BridgeArn: r.ARN,
	})
	return err
}

func (r *MediaConnectBridge) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *MediaConnectBridge) String() string {
	return ptr.ToString(r.Name)
}

// bridgeNeedsStop reports whether a bridge in the given state must be stopped before it can be deleted.
func bridgeNeedsStop(state string) bool {
	switch mediaconnecttypes.BridgeState(state) {
	case mediaconnecttypes.BridgeStateActive, mediaconnecttypes.BridgeStateStarting,
		mediaconnecttypes.BridgeStateDeploying, mediaconnecttypes.BridgeStateStartPending,
		mediaconnecttypes.BridgeStateUpdating:
		return true
	default:
		return false
	}
}
