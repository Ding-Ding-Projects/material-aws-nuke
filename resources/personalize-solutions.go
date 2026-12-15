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

const PersonalizeSolutionResource = "PersonalizeSolution"

// PersonalizeSolutionClient is the interface for the personalize operations
// that the PersonalizeSolution lister and resource use. It exists so the List and Remove paths
// can be exercised with a mock.
type PersonalizeSolutionClient interface {
	ListSolutions(ctx context.Context,
		params *personalize.ListSolutionsInput, optFns ...func(*personalize.Options),
	) (*personalize.ListSolutionsOutput, error)
	ListTagsForResource(ctx context.Context,
		params *personalize.ListTagsForResourceInput, optFns ...func(*personalize.Options),
	) (*personalize.ListTagsForResourceOutput, error)
	DeleteSolution(ctx context.Context,
		params *personalize.DeleteSolutionInput, optFns ...func(*personalize.Options),
	) (*personalize.DeleteSolutionOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     PersonalizeSolutionResource,
		Scope:    nuke.Account,
		Resource: &PersonalizeSolution{},
		Lister:   &PersonalizeSolutionLister{},
	})
}

type PersonalizeSolutionLister struct {
	mockSvc PersonalizeSolutionClient
}

func (l *PersonalizeSolutionLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc PersonalizeSolutionClient
	if l.mockSvc != nil {
		svc = l.mockSvc
	} else {
		svc = personalize.NewFromConfig(*opts.Config)
	}

	var resources []resource.Resource

	paginator := personalize.NewListSolutionsPaginator(svc, &personalize.ListSolutionsInput{
		MaxResults: aws.Int32(100),
	})

	for paginator.HasMorePages() {
		resp, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for i := range resp.Solutions {
			item := &resp.Solutions[i]
			newResource := &PersonalizeSolution{
				svc:           svc,
				Name:          item.Name,
				ARN:           item.SolutionArn,
				RecipeARN:     item.RecipeArn,
				Status:        item.Status,
				CreatedAt:     item.CreationDateTime,
				LastUpdatedAt: item.LastUpdatedDateTime,
			}

			if newResource.ARN != nil {
				tagsResp, err := svc.ListTagsForResource(ctx, &personalize.ListTagsForResourceInput{
					ResourceArn: newResource.ARN,
				})
				if err != nil {
					opts.Logger.WithError(err).Warnf("unable to fetch tags for PersonalizeSolution: %s", *newResource.ARN)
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

type PersonalizeSolution struct {
	svc           PersonalizeSolutionClient
	Name          *string
	ARN           *string
	RecipeARN     *string
	Status        *string
	CreatedAt     *time.Time
	LastUpdatedAt *time.Time
	Tags          map[string]string
}

func (r *PersonalizeSolution) Filter() error {
	if strings.HasPrefix(ptr.ToString(r.Status), "DELETE") {
		return fmt.Errorf("resource is already being deleted")
	}

	return nil
}

func (r *PersonalizeSolution) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteSolution(ctx, &personalize.DeleteSolutionInput{
		SolutionArn: r.ARN,
	})
	return err
}

// DependsOn returns the resource types that must be removed before this one.
func (r *PersonalizeSolution) DependsOn() []string {
	return []string{
		PersonalizeCampaignResource,
	}
}

func (r *PersonalizeSolution) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *PersonalizeSolution) String() string {
	return ptr.ToString(r.Name)
}
