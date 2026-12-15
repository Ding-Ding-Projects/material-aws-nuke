package resources

import (
	"context"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/frauddetector"
	frauddetectortypes "github.com/aws/aws-sdk-go-v2/service/frauddetector/types"

	"github.com/ekristen/libnuke/pkg/registry"
	"github.com/ekristen/libnuke/pkg/resource"
	"github.com/ekristen/libnuke/pkg/types"

	"github.com/ekristen/aws-nuke/v3/pkg/nuke"
)

const FraudDetectorModelResource = "FraudDetectorModel"

// FraudDetectorModelClient is the interface for the frauddetector operations used by the Fraud Detector model
// lister and resource. It exists so the List and Remove paths can be exercised with a mock.
type FraudDetectorModelClient interface {
	GetModels(ctx context.Context, params *frauddetector.GetModelsInput,
		optFns ...func(*frauddetector.Options)) (*frauddetector.GetModelsOutput, error)
	DeleteModel(ctx context.Context, params *frauddetector.DeleteModelInput,
		optFns ...func(*frauddetector.Options)) (*frauddetector.DeleteModelOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     FraudDetectorModelResource,
		Scope:    nuke.Account,
		Resource: &FraudDetectorModel{},
		Lister:   &FraudDetectorModelLister{},
		DependsOn: []string{
			FraudDetectorModelVersionResource,
		},
	})
}

type FraudDetectorModelLister struct {
	mockSvc FraudDetectorModelClient
}

func (l *FraudDetectorModelLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc FraudDetectorModelClient
	if l.mockSvc != nil {
		svc = l.mockSvc
	} else {
		svc = frauddetector.NewFromConfig(*opts.Config)
	}

	var resources []resource.Resource

	params := &frauddetector.GetModelsInput{}
	paginator := frauddetector.NewGetModelsPaginator(svc, params)

	for paginator.HasMorePages() {
		resp, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for i := range resp.Models {
			item := &resp.Models[i]
			resources = append(resources, &FraudDetectorModel{
				svc:           svc,
				ID:            item.ModelId,
				Type:          string(item.ModelType),
				ARN:           item.Arn,
				EventTypeName: item.EventTypeName,
				CreatedAt:     item.CreatedTime,
			})
		}
	}

	return resources, nil
}

// FraudDetectorModel represents a Fraud Detector model.
type FraudDetectorModel struct {
	svc           FraudDetectorModelClient
	ID            *string
	Type          string
	ARN           *string
	EventTypeName *string
	CreatedAt     *string
}

func (r *FraudDetectorModel) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteModel(ctx, &frauddetector.DeleteModelInput{
		ModelId:   r.ID,
		ModelType: frauddetectortypes.ModelTypeEnum(r.Type),
	})
	return err
}

func (r *FraudDetectorModel) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *FraudDetectorModel) String() string {
	return aws.ToString(r.ID)
}
