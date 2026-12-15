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

const ForecastDatasetResource = "ForecastDataset"

// ForecastDatasetClient is the interface for the forecast operations used by the Forecast dataset lister and
// resource. It exists so the List and Remove paths can be exercised with a mock.
type ForecastDatasetClient interface {
	ListDatasets(ctx context.Context, params *forecast.ListDatasetsInput,
		optFns ...func(*forecast.Options)) (*forecast.ListDatasetsOutput, error)
	ListTagsForResource(ctx context.Context, params *forecast.ListTagsForResourceInput,
		optFns ...func(*forecast.Options)) (*forecast.ListTagsForResourceOutput, error)
	DeleteResourceTree(ctx context.Context, params *forecast.DeleteResourceTreeInput,
		optFns ...func(*forecast.Options)) (*forecast.DeleteResourceTreeOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     ForecastDatasetResource,
		Scope:    nuke.Account,
		Resource: &ForecastDataset{},
		Lister:   &ForecastDatasetLister{},
		DependsOn: []string{
			ForecastDatasetGroupResource,
		},
	})
}

type ForecastDatasetLister struct {
	mockSvc ForecastDatasetClient
}

func (l *ForecastDatasetLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc ForecastDatasetClient
	if l.mockSvc != nil {
		svc = l.mockSvc
	} else {
		svc = forecast.NewFromConfig(*opts.Config)
	}

	var resources []resource.Resource

	params := &forecast.ListDatasetsInput{}
	paginator := forecast.NewListDatasetsPaginator(svc, params)

	for paginator.HasMorePages() {
		resp, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for i := range resp.Datasets {
			item := &resp.Datasets[i]
			tags := map[string]string{}
			tagsResp, err := svc.ListTagsForResource(ctx, &forecast.ListTagsForResourceInput{
				ResourceArn: item.DatasetArn,
			})
			if err != nil {
				opts.Logger.WithError(err).Warnf("unable to fetch tags for Forecast dataset: %s",
					aws.ToString(item.DatasetArn))
			} else {
				for _, tag := range tagsResp.Tags {
					tags[aws.ToString(tag.Key)] = aws.ToString(tag.Value)
				}
			}

			resources = append(resources, &ForecastDataset{
				svc:       svc,
				ARN:       item.DatasetArn,
				Name:      item.DatasetName,
				Type:      string(item.DatasetType),
				Domain:    string(item.Domain),
				CreatedAt: item.CreationTime,
				Tags:      tags,
			})
		}
	}

	return resources, nil
}

// ForecastDataset represents a Forecast dataset.
type ForecastDataset struct {
	svc       ForecastDatasetClient
	ARN       *string
	Name      *string
	Type      string
	Domain    string
	CreatedAt *time.Time
	Tags      map[string]string
}

// Remove uses DeleteResourceTree, which deletes the dataset together with the
// Forecast resources created from it, such as export jobs.
func (r *ForecastDataset) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteResourceTree(ctx, &forecast.DeleteResourceTreeInput{
		ResourceArn: r.ARN,
	})
	return err
}

func (r *ForecastDataset) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *ForecastDataset) String() string {
	return aws.ToString(r.Name)
}
