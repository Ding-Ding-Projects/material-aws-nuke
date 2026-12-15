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

const ForecastPredictorResource = "ForecastPredictor"

// ForecastPredictorClient is the interface for the forecast operations used by the Forecast predictor lister and
// resource. It exists so the List and Remove paths can be exercised with a mock.
type ForecastPredictorClient interface {
	ListPredictors(ctx context.Context, params *forecast.ListPredictorsInput,
		optFns ...func(*forecast.Options)) (*forecast.ListPredictorsOutput, error)
	ListTagsForResource(ctx context.Context, params *forecast.ListTagsForResourceInput,
		optFns ...func(*forecast.Options)) (*forecast.ListTagsForResourceOutput, error)
	DeleteResourceTree(ctx context.Context, params *forecast.DeleteResourceTreeInput,
		optFns ...func(*forecast.Options)) (*forecast.DeleteResourceTreeOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     ForecastPredictorResource,
		Scope:    nuke.Account,
		Resource: &ForecastPredictor{},
		Lister:   &ForecastPredictorLister{},
		DependsOn: []string{
			ForecastForecastResource,
		},
	})
}

type ForecastPredictorLister struct {
	mockSvc ForecastPredictorClient
}

func (l *ForecastPredictorLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc ForecastPredictorClient
	if l.mockSvc != nil {
		svc = l.mockSvc
	} else {
		svc = forecast.NewFromConfig(*opts.Config)
	}

	var resources []resource.Resource

	params := &forecast.ListPredictorsInput{}
	paginator := forecast.NewListPredictorsPaginator(svc, params)

	for paginator.HasMorePages() {
		resp, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for i := range resp.Predictors {
			item := &resp.Predictors[i]
			tags := map[string]string{}
			tagsResp, err := svc.ListTagsForResource(ctx, &forecast.ListTagsForResourceInput{
				ResourceArn: item.PredictorArn,
			})
			if err != nil {
				opts.Logger.WithError(err).Warnf("unable to fetch tags for Forecast predictor: %s",
					aws.ToString(item.PredictorArn))
			} else {
				for _, tag := range tagsResp.Tags {
					tags[aws.ToString(tag.Key)] = aws.ToString(tag.Value)
				}
			}

			resources = append(resources, &ForecastPredictor{
				svc:             svc,
				ARN:             item.PredictorArn,
				Name:            item.PredictorName,
				Status:          item.Status,
				IsAutoPredictor: item.IsAutoPredictor,
				DatasetGroupARN: item.DatasetGroupArn,
				CreatedAt:       item.CreationTime,
				Tags:            tags,
			})
		}
	}

	return resources, nil
}

// ForecastPredictor represents a Forecast predictor.
type ForecastPredictor struct {
	svc             ForecastPredictorClient
	ARN             *string
	Name            *string
	Status          *string
	IsAutoPredictor *bool
	DatasetGroupARN *string
	CreatedAt       *time.Time
	Tags            map[string]string
}

// Remove uses DeleteResourceTree, which deletes the predictor together with the
// Forecast resources created from it, such as export jobs.
func (r *ForecastPredictor) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteResourceTree(ctx, &forecast.DeleteResourceTreeInput{
		ResourceArn: r.ARN,
	})
	return err
}

func (r *ForecastPredictor) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *ForecastPredictor) String() string {
	return aws.ToString(r.Name)
}
