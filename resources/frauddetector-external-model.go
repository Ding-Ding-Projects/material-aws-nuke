package resources

import (
	"context"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/frauddetector"

	"github.com/ekristen/libnuke/pkg/registry"
	"github.com/ekristen/libnuke/pkg/resource"
	"github.com/ekristen/libnuke/pkg/types"

	"github.com/ekristen/aws-nuke/v3/pkg/nuke"
)

const FraudDetectorExternalModelResource = "FraudDetectorExternalModel"

// FraudDetectorExternalModelClient is the interface for the frauddetector operations used by the Fraud Detector
// external model lister and resource. It exists so the List and Remove paths can be exercised with a mock.
type FraudDetectorExternalModelClient interface {
	GetExternalModels(ctx context.Context, params *frauddetector.GetExternalModelsInput,
		optFns ...func(*frauddetector.Options)) (*frauddetector.GetExternalModelsOutput, error)
	DeleteExternalModel(ctx context.Context, params *frauddetector.DeleteExternalModelInput,
		optFns ...func(*frauddetector.Options)) (*frauddetector.DeleteExternalModelOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     FraudDetectorExternalModelResource,
		Scope:    nuke.Account,
		Resource: &FraudDetectorExternalModel{},
		Lister:   &FraudDetectorExternalModelLister{},
		DependsOn: []string{
			FraudDetectorDetectorVersionResource,
		},
	})
}

type FraudDetectorExternalModelLister struct {
	mockSvc FraudDetectorExternalModelClient
}

func (l *FraudDetectorExternalModelLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc FraudDetectorExternalModelClient
	if l.mockSvc != nil {
		svc = l.mockSvc
	} else {
		svc = frauddetector.NewFromConfig(*opts.Config)
	}

	var resources []resource.Resource

	params := &frauddetector.GetExternalModelsInput{}
	paginator := frauddetector.NewGetExternalModelsPaginator(svc, params)

	for paginator.HasMorePages() {
		resp, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for i := range resp.ExternalModels {
			item := &resp.ExternalModels[i]
			resources = append(resources, &FraudDetectorExternalModel{
				svc:       svc,
				Endpoint:  item.ModelEndpoint,
				ARN:       item.Arn,
				Source:    string(item.ModelSource),
				Status:    string(item.ModelEndpointStatus),
				CreatedAt: item.CreatedTime,
			})
		}
	}

	return resources, nil
}

// FraudDetectorExternalModel represents a Fraud Detector external model.
type FraudDetectorExternalModel struct {
	svc       FraudDetectorExternalModelClient
	Endpoint  *string
	ARN       *string
	Source    string
	Status    string
	CreatedAt *string
}

func (r *FraudDetectorExternalModel) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteExternalModel(ctx, &frauddetector.DeleteExternalModelInput{
		ModelEndpoint: r.Endpoint,
	})
	return err
}

func (r *FraudDetectorExternalModel) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *FraudDetectorExternalModel) String() string {
	return aws.ToString(r.Endpoint)
}
