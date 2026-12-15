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

const PersonalizeDatasetGroupResource = "PersonalizeDatasetGroup"

// PersonalizeDatasetGroupClient is the interface for the personalize operations
// that the PersonalizeDatasetGroup lister and resource use. It exists so the List and Remove paths
// can be exercised with a mock.
type PersonalizeDatasetGroupClient interface {
	ListDatasetGroups(ctx context.Context,
		params *personalize.ListDatasetGroupsInput, optFns ...func(*personalize.Options),
	) (*personalize.ListDatasetGroupsOutput, error)
	ListTagsForResource(ctx context.Context,
		params *personalize.ListTagsForResourceInput, optFns ...func(*personalize.Options),
	) (*personalize.ListTagsForResourceOutput, error)
	DeleteDatasetGroup(ctx context.Context,
		params *personalize.DeleteDatasetGroupInput, optFns ...func(*personalize.Options),
	) (*personalize.DeleteDatasetGroupOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     PersonalizeDatasetGroupResource,
		Scope:    nuke.Account,
		Resource: &PersonalizeDatasetGroup{},
		Lister:   &PersonalizeDatasetGroupLister{},
	})
}

type PersonalizeDatasetGroupLister struct {
	mockSvc PersonalizeDatasetGroupClient
}

func (l *PersonalizeDatasetGroupLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc PersonalizeDatasetGroupClient
	if l.mockSvc != nil {
		svc = l.mockSvc
	} else {
		svc = personalize.NewFromConfig(*opts.Config)
	}

	var resources []resource.Resource

	paginator := personalize.NewListDatasetGroupsPaginator(svc, &personalize.ListDatasetGroupsInput{
		MaxResults: aws.Int32(100),
	})

	for paginator.HasMorePages() {
		resp, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for i := range resp.DatasetGroups {
			item := &resp.DatasetGroups[i]
			newResource := &PersonalizeDatasetGroup{
				svc:           svc,
				Name:          item.Name,
				ARN:           item.DatasetGroupArn,
				Domain:        string(item.Domain),
				Status:        item.Status,
				CreatedAt:     item.CreationDateTime,
				LastUpdatedAt: item.LastUpdatedDateTime,
			}

			if newResource.ARN != nil {
				tagsResp, err := svc.ListTagsForResource(ctx, &personalize.ListTagsForResourceInput{
					ResourceArn: newResource.ARN,
				})
				if err != nil {
					opts.Logger.WithError(err).Warnf("unable to fetch tags for PersonalizeDatasetGroup: %s", *newResource.ARN)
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

type PersonalizeDatasetGroup struct {
	svc           PersonalizeDatasetGroupClient
	Name          *string
	ARN           *string
	Domain        string
	Status        *string
	CreatedAt     *time.Time
	LastUpdatedAt *time.Time
	Tags          map[string]string
}

func (r *PersonalizeDatasetGroup) Filter() error {
	if strings.HasPrefix(ptr.ToString(r.Status), "DELETE") {
		return fmt.Errorf("resource is already being deleted")
	}

	return nil
}

func (r *PersonalizeDatasetGroup) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteDatasetGroup(ctx, &personalize.DeleteDatasetGroupInput{
		DatasetGroupArn: r.ARN,
	})
	return err
}

// DependsOn returns the resource types that must be removed before this one.
func (r *PersonalizeDatasetGroup) DependsOn() []string {
	return []string{
		PersonalizeCampaignResource,
		PersonalizeSolutionResource,
		PersonalizeRecommenderResource,
		PersonalizeEventTrackerResource,
		PersonalizeFilterResource,
		PersonalizeMetricAttributionResource,
		PersonalizeDatasetResource,
	}
}

func (r *PersonalizeDatasetGroup) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *PersonalizeDatasetGroup) String() string {
	return ptr.ToString(r.Name)
}
