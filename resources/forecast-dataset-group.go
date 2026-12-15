package resources

import (
	"context"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/forecast"

	"github.com/ekristen/libnuke/pkg/registry"
	"github.com/ekristen/libnuke/pkg/resource"
	"github.com/ekristen/libnuke/pkg/types"

	"github.com/ekristen/aws-nuke/v3/pkg/nuke"
)

const ForecastDatasetGroupResource = "ForecastDatasetGroup"

// ForecastDatasetGroupClient is the interface for the forecast operations used by the Forecast dataset group
// lister and resource. It exists so the List and Remove paths can be exercised with a mock.
type ForecastDatasetGroupClient interface {
	ListDatasetGroups(ctx context.Context, params *forecast.ListDatasetGroupsInput,
		optFns ...func(*forecast.Options)) (*forecast.ListDatasetGroupsOutput, error)
	ListTagsForResource(ctx context.Context, params *forecast.ListTagsForResourceInput,
		optFns ...func(*forecast.Options)) (*forecast.ListTagsForResourceOutput, error)
	DeleteResourceTree(ctx context.Context, params *forecast.DeleteResourceTreeInput,
		optFns ...func(*forecast.Options)) (*forecast.DeleteResourceTreeOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     ForecastDatasetGroupResource,
		Scope:    nuke.Account,
		Resource: &ForecastDatasetGroup{},
		Lister:   &ForecastDatasetGroupLister{},
		DependsOn: []string{
			ForecastPredictorResource,
			ForecastForecastResource,
		},
	})
}

type ForecastDatasetGroupLister struct {
	mockSvc ForecastDatasetGroupClient
}

func (l *ForecastDatasetGroupLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc ForecastDatasetGroupClient
	if l.mockSvc != nil {
		svc = l.mockSvc
	} else {
		svc = forecast.NewFromConfig(*opts.Config)
	}

	var resources []resource.Resource

	params := &forecast.ListDatasetGroupsInput{}
	paginator := forecast.NewListDatasetGroupsPaginator(svc, params)

	for paginator.HasMorePages() {
		resp, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for i := range resp.DatasetGroups {
			item := &resp.DatasetGroups[i]
			tags := map[string]string{}
			tagsResp, err := svc.ListTagsForResource(ctx, &forecast.ListTagsForResourceInput{
				ResourceArn: item.DatasetGroupArn,
			})
			if err != nil {
				opts.Logger.WithError(err).Warnf("unable to fetch tags for Forecast dataset group: %s",
					aws.ToString(item.DatasetGroupArn))
			} else {
				for _, tag := range tagsResp.Tags {
					tags[aws.ToString(tag.Key)] = aws.ToString(tag.Value)
				}
			}

			resources = append(resources, &ForecastDatasetGroup{
				svc:       svc,
				ARN:       item.DatasetGroupArn,
				Name:      item.DatasetGroupName,
				CreatedAt: item.CreationTime,
				Tags:      tags,
			})
		}
	}

	return resources, nil
}

// ForecastDatasetGroup represents a Forecast dataset group.
type ForecastDatasetGroup struct {
	svc       ForecastDatasetGroupClient
	ARN       *string
	Name      *string
	CreatedAt *time.Time
	Tags      map[string]string
}

// Remove uses DeleteResourceTree, which deletes the dataset group together with the
// Forecast resources created from it, such as export jobs.
func (r *ForecastDatasetGroup) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteResourceTree(ctx, &forecast.DeleteResourceTreeInput{
		ResourceArn: r.ARN,
	})
	return err
}

func (r *ForecastDatasetGroup) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *ForecastDatasetGroup) String() string {
	return aws.ToString(r.Name)
}
