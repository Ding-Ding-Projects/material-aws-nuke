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

const PersonalizeDatasetResource = "PersonalizeDataset"

// PersonalizeDatasetClient is the interface for the personalize operations
// that the PersonalizeDataset lister and resource use. It exists so the List and Remove paths
// can be exercised with a mock.
type PersonalizeDatasetClient interface {
	ListDatasets(ctx context.Context,
		params *personalize.ListDatasetsInput, optFns ...func(*personalize.Options),
	) (*personalize.ListDatasetsOutput, error)
	ListTagsForResource(ctx context.Context,
		params *personalize.ListTagsForResourceInput, optFns ...func(*personalize.Options),
	) (*personalize.ListTagsForResourceOutput, error)
	DeleteDataset(ctx context.Context,
		params *personalize.DeleteDatasetInput, optFns ...func(*personalize.Options),
	) (*personalize.DeleteDatasetOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     PersonalizeDatasetResource,
		Scope:    nuke.Account,
		Resource: &PersonalizeDataset{},
		Lister:   &PersonalizeDatasetLister{},
	})
}

type PersonalizeDatasetLister struct {
	mockSvc PersonalizeDatasetClient
}

func (l *PersonalizeDatasetLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc PersonalizeDatasetClient
	if l.mockSvc != nil {
		svc = l.mockSvc
	} else {
		svc = personalize.NewFromConfig(*opts.Config)
	}

	var resources []resource.Resource

	paginator := personalize.NewListDatasetsPaginator(svc, &personalize.ListDatasetsInput{
		MaxResults: aws.Int32(100),
	})

	for paginator.HasMorePages() {
		resp, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for i := range resp.Datasets {
			item := &resp.Datasets[i]
			newResource := &PersonalizeDataset{
				svc:           svc,
				Name:          item.Name,
				ARN:           item.DatasetArn,
				DatasetType:   item.DatasetType,
				Status:        item.Status,
				CreatedAt:     item.CreationDateTime,
				LastUpdatedAt: item.LastUpdatedDateTime,
			}

			if newResource.ARN != nil {
				tagsResp, err := svc.ListTagsForResource(ctx, &personalize.ListTagsForResourceInput{
					ResourceArn: newResource.ARN,
				})
				if err != nil {
					opts.Logger.WithError(err).Warnf("unable to fetch tags for PersonalizeDataset: %s", *newResource.ARN)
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

type PersonalizeDataset struct {
	svc           PersonalizeDatasetClient
	Name          *string
	ARN           *string
	DatasetType   *string
	Status        *string
	CreatedAt     *time.Time
	LastUpdatedAt *time.Time
	Tags          map[string]string
}

func (r *PersonalizeDataset) Filter() error {
	if strings.HasPrefix(ptr.ToString(r.Status), "DELETE") {
		return fmt.Errorf("resource is already being deleted")
	}

	return nil
}

func (r *PersonalizeDataset) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteDataset(ctx, &personalize.DeleteDatasetInput{
		DatasetArn: r.ARN,
	})
	return err
}

// DependsOn returns the resource types that must be removed before this one.
func (r *PersonalizeDataset) DependsOn() []string {
	return []string{
		PersonalizeSolutionResource,
		PersonalizeRecommenderResource,
		PersonalizeEventTrackerResource,
		PersonalizeFilterResource,
		PersonalizeMetricAttributionResource,
	}
}

func (r *PersonalizeDataset) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *PersonalizeDataset) String() string {
	return ptr.ToString(r.Name)
}
