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

const MediaConnectRouterInputResource = "MediaConnectRouterInput"

// MediaConnectRouterInputClient is the interface for the mediaconnect operations
// that the MediaConnectRouterInput lister and resource use. It exists so the List and Remove paths
// can be exercised with a mock.
type MediaConnectRouterInputClient interface {
	ListRouterInputs(ctx context.Context,
		params *mediaconnect.ListRouterInputsInput, optFns ...func(*mediaconnect.Options),
	) (*mediaconnect.ListRouterInputsOutput, error)
	DeleteRouterInput(ctx context.Context,
		params *mediaconnect.DeleteRouterInputInput, optFns ...func(*mediaconnect.Options),
	) (*mediaconnect.DeleteRouterInputOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     MediaConnectRouterInputResource,
		Scope:    nuke.Account,
		Resource: &MediaConnectRouterInput{},
		Lister:   &MediaConnectRouterInputLister{},
	})
}

type MediaConnectRouterInputLister struct {
	mockSvc MediaConnectRouterInputClient
}

// List returns the router inputs in the current region. Router inputs are global MediaConnect
// resources, so items that report a different region are skipped to avoid listing them twice.
func (l *MediaConnectRouterInputLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc MediaConnectRouterInputClient
	if l.mockSvc != nil {
		svc = l.mockSvc
	} else {
		svc = mediaconnect.NewFromConfig(*opts.Config)
	}

	var resources []resource.Resource

	paginator := mediaconnect.NewListRouterInputsPaginator(svc, &mediaconnect.ListRouterInputsInput{
		MaxResults: aws.Int32(100),
	})

	for paginator.HasMorePages() {
		resp, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for i := range resp.RouterInputs {
			item := &resp.RouterInputs[i]
			if item.RegionName != nil && opts.Region != nil && *item.RegionName != opts.Region.Name {
				continue
			}

			newResource := &MediaConnectRouterInput{
				svc:        svc,
				ARN:        item.Arn,
				ID:         item.Id,
				Name:       item.Name,
				State:      string(item.State),
				InputType:  string(item.InputType),
				RegionName: item.RegionName,
				CreatedAt:  item.CreatedAt,
			}

			resources = append(resources, newResource)
		}
	}

	return resources, nil
}

type MediaConnectRouterInput struct {
	svc        MediaConnectRouterInputClient
	ARN        *string
	ID         *string
	Name       *string
	State      string
	InputType  string
	RegionName *string
	CreatedAt  *time.Time
}

func (r *MediaConnectRouterInput) Filter() error {
	if r.State == string(mediaconnecttypes.RouterInputStateDeleting) {
		return fmt.Errorf("router input is already being deleted")
	}

	return nil
}

func (r *MediaConnectRouterInput) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteRouterInput(ctx, &mediaconnect.DeleteRouterInputInput{
		Arn: r.ARN,
	})
	return err
}

func (r *MediaConnectRouterInput) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *MediaConnectRouterInput) String() string {
	return ptr.ToString(r.Name)
}
