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

const FraudDetectorDetectorResource = "FraudDetectorDetector"

// FraudDetectorDetectorClient is the interface for the frauddetector operations used by the Fraud Detector
// detector lister and resource. It exists so the List and Remove paths can be exercised with a mock.
type FraudDetectorDetectorClient interface {
	GetDetectors(ctx context.Context, params *frauddetector.GetDetectorsInput,
		optFns ...func(*frauddetector.Options)) (*frauddetector.GetDetectorsOutput, error)
	DeleteDetector(ctx context.Context, params *frauddetector.DeleteDetectorInput,
		optFns ...func(*frauddetector.Options)) (*frauddetector.DeleteDetectorOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     FraudDetectorDetectorResource,
		Scope:    nuke.Account,
		Resource: &FraudDetectorDetector{},
		Lister:   &FraudDetectorDetectorLister{},
		DependsOn: []string{
			FraudDetectorDetectorVersionResource,
			FraudDetectorRuleResource,
		},
	})
}

type FraudDetectorDetectorLister struct {
	mockSvc FraudDetectorDetectorClient
}

func (l *FraudDetectorDetectorLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc FraudDetectorDetectorClient
	if l.mockSvc != nil {
		svc = l.mockSvc
	} else {
		svc = frauddetector.NewFromConfig(*opts.Config)
	}

	var resources []resource.Resource

	params := &frauddetector.GetDetectorsInput{}
	paginator := frauddetector.NewGetDetectorsPaginator(svc, params)

	for paginator.HasMorePages() {
		resp, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for i := range resp.Detectors {
			item := &resp.Detectors[i]
			resources = append(resources, &FraudDetectorDetector{
				svc:           svc,
				ID:            item.DetectorId,
				ARN:           item.Arn,
				EventTypeName: item.EventTypeName,
				CreatedAt:     item.CreatedTime,
			})
		}
	}

	return resources, nil
}

// FraudDetectorDetector represents a Fraud Detector detector.
type FraudDetectorDetector struct {
	svc           FraudDetectorDetectorClient
	ID            *string
	ARN           *string
	EventTypeName *string
	CreatedAt     *string
}

func (r *FraudDetectorDetector) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteDetector(ctx, &frauddetector.DeleteDetectorInput{
		DetectorId: r.ID,
	})
	return err
}

func (r *FraudDetectorDetector) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *FraudDetectorDetector) String() string {
	return aws.ToString(r.ID)
}
