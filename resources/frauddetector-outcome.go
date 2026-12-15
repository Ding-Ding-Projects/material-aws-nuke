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

const FraudDetectorOutcomeResource = "FraudDetectorOutcome"

// FraudDetectorOutcomeClient is the interface for the frauddetector operations used by the Fraud Detector
// outcome lister and resource. It exists so the List and Remove paths can be exercised with a mock.
type FraudDetectorOutcomeClient interface {
	GetOutcomes(ctx context.Context, params *frauddetector.GetOutcomesInput,
		optFns ...func(*frauddetector.Options)) (*frauddetector.GetOutcomesOutput, error)
	DeleteOutcome(ctx context.Context, params *frauddetector.DeleteOutcomeInput,
		optFns ...func(*frauddetector.Options)) (*frauddetector.DeleteOutcomeOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     FraudDetectorOutcomeResource,
		Scope:    nuke.Account,
		Resource: &FraudDetectorOutcome{},
		Lister:   &FraudDetectorOutcomeLister{},
		DependsOn: []string{
			FraudDetectorRuleResource,
		},
	})
}

type FraudDetectorOutcomeLister struct {
	mockSvc FraudDetectorOutcomeClient
}

func (l *FraudDetectorOutcomeLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc FraudDetectorOutcomeClient
	if l.mockSvc != nil {
		svc = l.mockSvc
	} else {
		svc = frauddetector.NewFromConfig(*opts.Config)
	}

	var resources []resource.Resource

	params := &frauddetector.GetOutcomesInput{}
	paginator := frauddetector.NewGetOutcomesPaginator(svc, params)

	for paginator.HasMorePages() {
		resp, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for i := range resp.Outcomes {
			item := &resp.Outcomes[i]
			resources = append(resources, &FraudDetectorOutcome{
				svc:       svc,
				Name:      item.Name,
				ARN:       item.Arn,
				CreatedAt: item.CreatedTime,
			})
		}
	}

	return resources, nil
}

// FraudDetectorOutcome represents a Fraud Detector outcome.
type FraudDetectorOutcome struct {
	svc       FraudDetectorOutcomeClient
	Name      *string
	ARN       *string
	CreatedAt *string
}

func (r *FraudDetectorOutcome) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteOutcome(ctx, &frauddetector.DeleteOutcomeInput{
		Name: r.Name,
	})
	return err
}

func (r *FraudDetectorOutcome) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *FraudDetectorOutcome) String() string {
	return aws.ToString(r.Name)
}
