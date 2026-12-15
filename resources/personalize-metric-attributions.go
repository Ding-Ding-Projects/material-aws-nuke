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

const PersonalizeMetricAttributionResource = "PersonalizeMetricAttribution"

// PersonalizeMetricAttributionClient is the interface for the personalize operations
// that the PersonalizeMetricAttribution lister and resource use. It exists so the List and Remove paths
// can be exercised with a mock.
type PersonalizeMetricAttributionClient interface {
	ListMetricAttributions(ctx context.Context,
		params *personalize.ListMetricAttributionsInput, optFns ...func(*personalize.Options),
	) (*personalize.ListMetricAttributionsOutput, error)
	ListTagsForResource(ctx context.Context,
		params *personalize.ListTagsForResourceInput, optFns ...func(*personalize.Options),
	) (*personalize.ListTagsForResourceOutput, error)
	DeleteMetricAttribution(ctx context.Context,
		params *personalize.DeleteMetricAttributionInput, optFns ...func(*personalize.Options),
	) (*personalize.DeleteMetricAttributionOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     PersonalizeMetricAttributionResource,
		Scope:    nuke.Account,
		Resource: &PersonalizeMetricAttribution{},
		Lister:   &PersonalizeMetricAttributionLister{},
	})
}

type PersonalizeMetricAttributionLister struct {
	mockSvc PersonalizeMetricAttributionClient
}

func (l *PersonalizeMetricAttributionLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc PersonalizeMetricAttributionClient
	if l.mockSvc != nil {
		svc = l.mockSvc
	} else {
		svc = personalize.NewFromConfig(*opts.Config)
	}

	var resources []resource.Resource

	paginator := personalize.NewListMetricAttributionsPaginator(svc, &personalize.ListMetricAttributionsInput{
		MaxResults: aws.Int32(100),
	})

	for paginator.HasMorePages() {
		resp, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for i := range resp.MetricAttributions {
			item := &resp.MetricAttributions[i]
			newResource := &PersonalizeMetricAttribution{
				svc:           svc,
				Name:          item.Name,
				ARN:           item.MetricAttributionArn,
				Status:        item.Status,
				CreatedAt:     item.CreationDateTime,
				LastUpdatedAt: item.LastUpdatedDateTime,
			}

			if newResource.ARN != nil {
				tagsResp, err := svc.ListTagsForResource(ctx, &personalize.ListTagsForResourceInput{
					ResourceArn: newResource.ARN,
				})
				if err != nil {
					opts.Logger.WithError(err).Warnf("unable to fetch tags for PersonalizeMetricAttribution: %s", *newResource.ARN)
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

type PersonalizeMetricAttribution struct {
	svc           PersonalizeMetricAttributionClient
	Name          *string
	ARN           *string
	Status        *string
	CreatedAt     *time.Time
	LastUpdatedAt *time.Time
	Tags          map[string]string
}

func (r *PersonalizeMetricAttribution) Filter() error {
	if strings.HasPrefix(ptr.ToString(r.Status), "DELETE") {
		return fmt.Errorf("resource is already being deleted")
	}

	return nil
}

func (r *PersonalizeMetricAttribution) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteMetricAttribution(ctx, &personalize.DeleteMetricAttributionInput{
		MetricAttributionArn: r.ARN,
	})
	return err
}

func (r *PersonalizeMetricAttribution) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *PersonalizeMetricAttribution) String() string {
	return ptr.ToString(r.Name)
}
