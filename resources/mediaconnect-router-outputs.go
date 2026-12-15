package resources

import (
	"context"
	"fmt"
	"time"

	"github.com/gotidy/ptr"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/mediaconnect"
	mediaconnecttypes "github.com/aws/aws-sdk-go-v2/service/mediaconnect/types"

	"github.com/ekristen/libnuke/pkg/registry"
	"github.com/ekristen/libnuke/pkg/resource"
	"github.com/ekristen/libnuke/pkg/types"

	"github.com/ekristen/aws-nuke/v3/pkg/nuke"
)

const MediaConnectRouterOutputResource = "MediaConnectRouterOutput"

// MediaConnectRouterOutputClient is the interface for the mediaconnect operations
// that the MediaConnectRouterOutput lister and resource use. It exists so the List and Remove paths
// can be exercised with a mock.
type MediaConnectRouterOutputClient interface {
	ListRouterOutputs(ctx context.Context,
		params *mediaconnect.ListRouterOutputsInput, optFns ...func(*mediaconnect.Options),
	) (*mediaconnect.ListRouterOutputsOutput, error)
	DeleteRouterOutput(ctx context.Context,
		params *mediaconnect.DeleteRouterOutputInput, optFns ...func(*mediaconnect.Options),
	) (*mediaconnect.DeleteRouterOutputOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     MediaConnectRouterOutputResource,
		Scope:    nuke.Account,
		Resource: &MediaConnectRouterOutput{},
		Lister:   &MediaConnectRouterOutputLister{},
	})
}

type MediaConnectRouterOutputLister struct {
	mockSvc MediaConnectRouterOutputClient
}

// List returns the router outputs in the current region. Router outputs are global MediaConnect
// resources, so items that report a different region are skipped to avoid listing them twice.
func (l *MediaConnectRouterOutputLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc MediaConnectRouterOutputClient
	if l.mockSvc != nil {
		svc = l.mockSvc
	} else {
		svc = mediaconnect.NewFromConfig(*opts.Config)
	}

	var resources []resource.Resource

	paginator := mediaconnect.NewListRouterOutputsPaginator(svc, &mediaconnect.ListRouterOutputsInput{
		MaxResults: aws.Int32(100),
	})

	for paginator.HasMorePages() {
		resp, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for i := range resp.RouterOutputs {
			item := &resp.RouterOutputs[i]
			if item.RegionName != nil && opts.Region != nil && *item.RegionName != opts.Region.Name {
				continue
			}

			newResource := &MediaConnectRouterOutput{
				svc:        svc,
				ARN:        item.Arn,
				ID:         item.Id,
				Name:       item.Name,
				State:      string(item.State),
				OutputType: string(item.OutputType),
				RegionName: item.RegionName,
				CreatedAt:  item.CreatedAt,
			}

			resources = append(resources, newResource)
		}
	}

	return resources, nil
}

type MediaConnectRouterOutput struct {
	svc        MediaConnectRouterOutputClient
	ARN        *string
	ID         *string
	Name       *string
	State      string
	OutputType string
	RegionName *string
	CreatedAt  *time.Time
}

func (r *MediaConnectRouterOutput) Filter() error {
	if r.State == string(mediaconnecttypes.RouterOutputStateDeleting) {
		return fmt.Errorf("router output is already being deleted")
	}

	return nil
}

func (r *MediaConnectRouterOutput) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteRouterOutput(ctx, &mediaconnect.DeleteRouterOutputInput{
		Arn: r.ARN,
	})
	return err
}

func (r *MediaConnectRouterOutput) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *MediaConnectRouterOutput) String() string {
	return ptr.ToString(r.Name)
}
