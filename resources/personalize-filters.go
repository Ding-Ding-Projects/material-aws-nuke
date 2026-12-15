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

const PersonalizeFilterResource = "PersonalizeFilter"

// PersonalizeFilterClient is the interface for the personalize operations
// that the PersonalizeFilter lister and resource use. It exists so the List and Remove paths
// can be exercised with a mock.
type PersonalizeFilterClient interface {
	ListFilters(ctx context.Context,
		params *personalize.ListFiltersInput, optFns ...func(*personalize.Options),
	) (*personalize.ListFiltersOutput, error)
	ListTagsForResource(ctx context.Context,
		params *personalize.ListTagsForResourceInput, optFns ...func(*personalize.Options),
	) (*personalize.ListTagsForResourceOutput, error)
	DeleteFilter(ctx context.Context,
		params *personalize.DeleteFilterInput, optFns ...func(*personalize.Options),
	) (*personalize.DeleteFilterOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     PersonalizeFilterResource,
		Scope:    nuke.Account,
		Resource: &PersonalizeFilter{},
		Lister:   &PersonalizeFilterLister{},
	})
}

type PersonalizeFilterLister struct {
	mockSvc PersonalizeFilterClient
}

func (l *PersonalizeFilterLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc PersonalizeFilterClient
	if l.mockSvc != nil {
		svc = l.mockSvc
	} else {
		svc = personalize.NewFromConfig(*opts.Config)
	}

	var resources []resource.Resource

	paginator := personalize.NewListFiltersPaginator(svc, &personalize.ListFiltersInput{
		MaxResults: aws.Int32(100),
	})

	for paginator.HasMorePages() {
		resp, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for i := range resp.Filters {
			item := &resp.Filters[i]
			newResource := &PersonalizeFilter{
				svc:             svc,
				Name:            item.Name,
				ARN:             item.FilterArn,
				DatasetGroupARN: item.DatasetGroupArn,
				Status:          item.Status,
				CreatedAt:       item.CreationDateTime,
				LastUpdatedAt:   item.LastUpdatedDateTime,
			}

			if newResource.ARN != nil {
				tagsResp, err := svc.ListTagsForResource(ctx, &personalize.ListTagsForResourceInput{
					ResourceArn: newResource.ARN,
				})
				if err != nil {
					opts.Logger.WithError(err).Warnf("unable to fetch tags for PersonalizeFilter: %s", *newResource.ARN)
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

type PersonalizeFilter struct {
	svc             PersonalizeFilterClient
	Name            *string
	ARN             *string
	DatasetGroupARN *string
	Status          *string
	CreatedAt       *time.Time
	LastUpdatedAt   *time.Time
	Tags            map[string]string
}

func (r *PersonalizeFilter) Filter() error {
	if strings.HasPrefix(ptr.ToString(r.Status), "DELETE") {
		return fmt.Errorf("resource is already being deleted")
	}

	return nil
}

func (r *PersonalizeFilter) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteFilter(ctx, &personalize.DeleteFilterInput{
		FilterArn: r.ARN,
	})
	return err
}

func (r *PersonalizeFilter) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *PersonalizeFilter) String() string {
	return ptr.ToString(r.Name)
}
