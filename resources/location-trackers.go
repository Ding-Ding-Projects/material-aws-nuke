package resources

import (
	"context"
	"time"

	"github.com/aws/aws-sdk-go-v2/service/location"

	"github.com/ekristen/libnuke/pkg/registry"
	"github.com/ekristen/libnuke/pkg/resource"
	"github.com/ekristen/libnuke/pkg/types"

	"github.com/ekristen/aws-nuke/v3/pkg/nuke"
)

const LocationTrackerResource = "LocationTracker"

// LocationTrackerClient is the interface for the location operations used by the
// LocationTracker lister and resource. It exists so the List and Remove paths can be
// exercised with a mock.
type LocationTrackerClient interface {
	ListTrackers(ctx context.Context, params *location.ListTrackersInput,
		optFns ...func(*location.Options)) (*location.ListTrackersOutput, error)
	DeleteTracker(ctx context.Context, params *location.DeleteTrackerInput,
		optFns ...func(*location.Options)) (*location.DeleteTrackerOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     LocationTrackerResource,
		Scope:    nuke.Account,
		Resource: &LocationTracker{},
		Lister:   &LocationTrackerLister{},
	})
}

type LocationTrackerLister struct {
	mockSvc LocationTrackerClient
}

func (l *LocationTrackerLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc LocationTrackerClient
	if l.mockSvc != nil {
		svc = l.mockSvc
	} else {
		svc = location.NewFromConfig(*opts.Config)
	}

	var resources []resource.Resource

	params := &location.ListTrackersInput{}

	paginator := location.NewListTrackersPaginator(svc, params)

	for paginator.HasMorePages() {
		resp, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for i := range resp.Entries {
			item := &resp.Entries[i]
			resources = append(resources, &LocationTracker{
				svc:         svc,
				Name:        item.TrackerName,
				Description: item.Description,
				CreatedAt:   item.CreateTime,
				UpdatedAt:   item.UpdateTime,
			})
		}
	}

	return resources, nil
}

type LocationTracker struct {
	svc         LocationTrackerClient
	Name        *string
	Description *string
	CreatedAt   *time.Time
	UpdatedAt   *time.Time
}

func (r *LocationTracker) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteTracker(ctx, &location.DeleteTrackerInput{
		TrackerName: r.Name,
	})
	return err
}

func (r *LocationTracker) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *LocationTracker) String() string {
	return *r.Name
}
