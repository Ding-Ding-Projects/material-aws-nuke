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

const ForecastForecastResource = "ForecastForecast"

// ForecastForecastClient is the interface for the forecast operations used by the Forecast forecast lister and
// resource. It exists so the List and Remove paths can be exercised with a mock.
type ForecastForecastClient interface {
	ListForecasts(ctx context.Context, params *forecast.ListForecastsInput,
		optFns ...func(*forecast.Options)) (*forecast.ListForecastsOutput, error)
	ListTagsForResource(ctx context.Context, params *forecast.ListTagsForResourceInput,
		optFns ...func(*forecast.Options)) (*forecast.ListTagsForResourceOutput, error)
	DeleteResourceTree(ctx context.Context, params *forecast.DeleteResourceTreeInput,
		optFns ...func(*forecast.Options)) (*forecast.DeleteResourceTreeOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     ForecastForecastResource,
		Scope:    nuke.Account,
		Resource: &ForecastForecast{},
		Lister:   &ForecastForecastLister{},
	})
}

type ForecastForecastLister struct {
	mockSvc ForecastForecastClient
}

func (l *ForecastForecastLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc ForecastForecastClient
	if l.mockSvc != nil {
		svc = l.mockSvc
	} else {
		svc = forecast.NewFromConfig(*opts.Config)
	}

	var resources []resource.Resource

	params := &forecast.ListForecastsInput{}
	paginator := forecast.NewListForecastsPaginator(svc, params)

	for paginator.HasMorePages() {
		resp, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for i := range resp.Forecasts {
			item := &resp.Forecasts[i]
			tags := map[string]string{}
			tagsResp, err := svc.ListTagsForResource(ctx, &forecast.ListTagsForResourceInput{
				ResourceArn: item.ForecastArn,
			})
			if err != nil {
				opts.Logger.WithError(err).Warnf("unable to fetch tags for Forecast forecast: %s",
					aws.ToString(item.ForecastArn))
			} else {
				for _, tag := range tagsResp.Tags {
					tags[aws.ToString(tag.Key)] = aws.ToString(tag.Value)
				}
			}

			resources = append(resources, &ForecastForecast{
				svc:          svc,
				ARN:          item.ForecastArn,
				Name:         item.ForecastName,
				Status:       item.Status,
				PredictorARN: item.PredictorArn,
				CreatedAt:    item.CreationTime,
				Tags:         tags,
			})
		}
	}

	return resources, nil
}

// ForecastForecast represents a Forecast forecast.
type ForecastForecast struct {
	svc          ForecastForecastClient
	ARN          *string
	Name         *string
	Status       *string
	PredictorARN *string
	CreatedAt    *time.Time
	Tags         map[string]string
}

// Remove uses DeleteResourceTree, which deletes the forecast together with the
// Forecast resources created from it, such as export jobs.
func (r *ForecastForecast) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteResourceTree(ctx, &forecast.DeleteResourceTreeInput{
		ResourceArn: r.ARN,
	})
	return err
}

func (r *ForecastForecast) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *ForecastForecast) String() string {
	return aws.ToString(r.Name)
}
