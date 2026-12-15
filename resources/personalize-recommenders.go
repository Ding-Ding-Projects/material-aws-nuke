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

const PersonalizeRecommenderResource = "PersonalizeRecommender"

// PersonalizeRecommenderClient is the interface for the personalize operations
// that the PersonalizeRecommender lister and resource use. It exists so the List and Remove paths
// can be exercised with a mock.
type PersonalizeRecommenderClient interface {
	ListRecommenders(ctx context.Context,
		params *personalize.ListRecommendersInput, optFns ...func(*personalize.Options),
	) (*personalize.ListRecommendersOutput, error)
	ListTagsForResource(ctx context.Context,
		params *personalize.ListTagsForResourceInput, optFns ...func(*personalize.Options),
	) (*personalize.ListTagsForResourceOutput, error)
	DeleteRecommender(ctx context.Context,
		params *personalize.DeleteRecommenderInput, optFns ...func(*personalize.Options),
	) (*personalize.DeleteRecommenderOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     PersonalizeRecommenderResource,
		Scope:    nuke.Account,
		Resource: &PersonalizeRecommender{},
		Lister:   &PersonalizeRecommenderLister{},
	})
}

type PersonalizeRecommenderLister struct {
	mockSvc PersonalizeRecommenderClient
}

func (l *PersonalizeRecommenderLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc PersonalizeRecommenderClient
	if l.mockSvc != nil {
		svc = l.mockSvc
	} else {
		svc = personalize.NewFromConfig(*opts.Config)
	}

	var resources []resource.Resource

	paginator := personalize.NewListRecommendersPaginator(svc, &personalize.ListRecommendersInput{
		MaxResults: aws.Int32(100),
	})

	for paginator.HasMorePages() {
		resp, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for i := range resp.Recommenders {
			item := &resp.Recommenders[i]
			newResource := &PersonalizeRecommender{
				svc:             svc,
				Name:            item.Name,
				ARN:             item.RecommenderArn,
				DatasetGroupARN: item.DatasetGroupArn,
				RecipeARN:       item.RecipeArn,
				Status:          item.Status,
				CreatedAt:       item.CreationDateTime,
				LastUpdatedAt:   item.LastUpdatedDateTime,
			}

			if newResource.ARN != nil {
				tagsResp, err := svc.ListTagsForResource(ctx, &personalize.ListTagsForResourceInput{
					ResourceArn: newResource.ARN,
				})
				if err != nil {
					opts.Logger.WithError(err).Warnf("unable to fetch tags for PersonalizeRecommender: %s", *newResource.ARN)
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

type PersonalizeRecommender struct {
	svc             PersonalizeRecommenderClient
	Name            *string
	ARN             *string
	DatasetGroupARN *string
	RecipeARN       *string
	Status          *string
	CreatedAt       *time.Time
	LastUpdatedAt   *time.Time
	Tags            map[string]string
}

func (r *PersonalizeRecommender) Filter() error {
	if strings.HasPrefix(ptr.ToString(r.Status), "DELETE") {
		return fmt.Errorf("resource is already being deleted")
	}

	return nil
}

func (r *PersonalizeRecommender) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteRecommender(ctx, &personalize.DeleteRecommenderInput{
		RecommenderArn: r.ARN,
	})
	return err
}

func (r *PersonalizeRecommender) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *PersonalizeRecommender) String() string {
	return ptr.ToString(r.Name)
}
