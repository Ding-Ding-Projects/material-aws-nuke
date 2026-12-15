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

const FraudDetectorEventTypeResource = "FraudDetectorEventType"

// FraudDetectorEventTypeClient is the interface for the frauddetector operations used by the Fraud Detector
// event type lister and resource. It exists so the List and Remove paths can be exercised with a mock.
type FraudDetectorEventTypeClient interface {
	GetEventTypes(ctx context.Context, params *frauddetector.GetEventTypesInput,
		optFns ...func(*frauddetector.Options)) (*frauddetector.GetEventTypesOutput, error)
	DeleteEventType(ctx context.Context, params *frauddetector.DeleteEventTypeInput,
		optFns ...func(*frauddetector.Options)) (*frauddetector.DeleteEventTypeOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     FraudDetectorEventTypeResource,
		Scope:    nuke.Account,
		Resource: &FraudDetectorEventType{},
		Lister:   &FraudDetectorEventTypeLister{},
		DependsOn: []string{
			FraudDetectorDetectorResource,
			FraudDetectorModelResource,
		},
	})
}

type FraudDetectorEventTypeLister struct {
	mockSvc FraudDetectorEventTypeClient
}

func (l *FraudDetectorEventTypeLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc FraudDetectorEventTypeClient
	if l.mockSvc != nil {
		svc = l.mockSvc
	} else {
		svc = frauddetector.NewFromConfig(*opts.Config)
	}

	var resources []resource.Resource

	params := &frauddetector.GetEventTypesInput{}
	paginator := frauddetector.NewGetEventTypesPaginator(svc, params)

	for paginator.HasMorePages() {
		resp, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for i := range resp.EventTypes {
			item := &resp.EventTypes[i]
			resources = append(resources, &FraudDetectorEventType{
				svc:       svc,
				Name:      item.Name,
				ARN:       item.Arn,
				CreatedAt: item.CreatedTime,
			})
		}
	}

	return resources, nil
}

// FraudDetectorEventType represents a Fraud Detector event type.
type FraudDetectorEventType struct {
	svc       FraudDetectorEventTypeClient
	Name      *string
	ARN       *string
	CreatedAt *string
}

func (r *FraudDetectorEventType) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteEventType(ctx, &frauddetector.DeleteEventTypeInput{
		Name: r.Name,
	})
	return err
}

func (r *FraudDetectorEventType) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *FraudDetectorEventType) String() string {
	return aws.ToString(r.Name)
}
