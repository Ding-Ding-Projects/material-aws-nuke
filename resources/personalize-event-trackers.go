package resources

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/gotidy/ptr"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/personalize"

	"github.com/ekristen/libnuke/pkg/registry"
	"github.com/ekristen/libnuke/pkg/resource"
	"github.com/ekristen/libnuke/pkg/types"

	"github.com/ekristen/aws-nuke/v3/pkg/nuke"
)

const PersonalizeEventTrackerResource = "PersonalizeEventTracker"

// PersonalizeEventTrackerClient is the interface for the personalize operations
// that the PersonalizeEventTracker lister and resource use. It exists so the List and Remove paths
// can be exercised with a mock.
type PersonalizeEventTrackerClient interface {
	ListEventTrackers(ctx context.Context,
		params *personalize.ListEventTrackersInput, optFns ...func(*personalize.Options),
	) (*personalize.ListEventTrackersOutput, error)
	ListTagsForResource(ctx context.Context,
		params *personalize.ListTagsForResourceInput, optFns ...func(*personalize.Options),
	) (*personalize.ListTagsForResourceOutput, error)
	DeleteEventTracker(ctx context.Context,
		params *personalize.DeleteEventTrackerInput, optFns ...func(*personalize.Options),
	) (*personalize.DeleteEventTrackerOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     PersonalizeEventTrackerResource,
		Scope:    nuke.Account,
		Resource: &PersonalizeEventTracker{},
		Lister:   &PersonalizeEventTrackerLister{},
	})
}

type PersonalizeEventTrackerLister struct {
	mockSvc PersonalizeEventTrackerClient
}

func (l *PersonalizeEventTrackerLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc PersonalizeEventTrackerClient
	if l.mockSvc != nil {
		svc = l.mockSvc
	} else {
		svc = personalize.NewFromConfig(*opts.Config)
	}

	var resources []resource.Resource

	paginator := personalize.NewListEventTrackersPaginator(svc, &personalize.ListEventTrackersInput{
		MaxResults: aws.Int32(100),
	})

	for paginator.HasMorePages() {
		resp, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for i := range resp.EventTrackers {
			item := &resp.EventTrackers[i]
			newResource := &PersonalizeEventTracker{
				svc:           svc,
				Name:          item.Name,
				ARN:           item.EventTrackerArn,
				Status:        item.Status,
				CreatedAt:     item.CreationDateTime,
				LastUpdatedAt: item.LastUpdatedDateTime,
			}

			if newResource.ARN != nil {
				tagsResp, err := svc.ListTagsForResource(ctx, &personalize.ListTagsForResourceInput{
					ResourceArn: newResource.ARN,
				})
				if err != nil {
					opts.Logger.WithError(err).Warnf("unable to fetch tags for PersonalizeEventTracker: %s", *newResource.ARN)
				} else {
					newResource.Tags = make(map[string]string)
					for _, tag := range tagsResp.Tags {
						newResource.Tags[ptr.ToString(tag.TagKey)] = ptr.ToString(tag.TagValue)
					}
				}
			}

			resources = append(resources, newResource)
		}
	}

	return resources, nil
}

type PersonalizeEventTracker struct {
	svc           PersonalizeEventTrackerClient
	Name          *string
	ARN           *string
	Status        *string
	CreatedAt     *time.Time
	LastUpdatedAt *time.Time
	Tags          map[string]string
}

func (r *PersonalizeEventTracker) Filter() error {
	if strings.HasPrefix(ptr.ToString(r.Status), "DELETE") {
		return fmt.Errorf("resource is already being deleted")
	}

	return nil
}

func (r *PersonalizeEventTracker) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteEventTracker(ctx, &personalize.DeleteEventTrackerInput{
		EventTrackerArn: r.ARN,
	})
	return err
}

func (r *PersonalizeEventTracker) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *PersonalizeEventTracker) String() string {
	return ptr.ToString(r.Name)
}
