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

const FraudDetectorEntityTypeResource = "FraudDetectorEntityType"

// FraudDetectorEntityTypeClient is the interface for the frauddetector operations used by the Fraud Detector
// entity type lister and resource. It exists so the List and Remove paths can be exercised with a mock.
type FraudDetectorEntityTypeClient interface {
	GetEntityTypes(ctx context.Context, params *frauddetector.GetEntityTypesInput,
		optFns ...func(*frauddetector.Options)) (*frauddetector.GetEntityTypesOutput, error)
	DeleteEntityType(ctx context.Context, params *frauddetector.DeleteEntityTypeInput,
		optFns ...func(*frauddetector.Options)) (*frauddetector.DeleteEntityTypeOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     FraudDetectorEntityTypeResource,
		Scope:    nuke.Account,
		Resource: &FraudDetectorEntityType{},
		Lister:   &FraudDetectorEntityTypeLister{},
		DependsOn: []string{
			FraudDetectorEventTypeResource,
		},
	})
}

type FraudDetectorEntityTypeLister struct {
	mockSvc FraudDetectorEntityTypeClient
}

func (l *FraudDetectorEntityTypeLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc FraudDetectorEntityTypeClient
	if l.mockSvc != nil {
		svc = l.mockSvc
	} else {
		svc = frauddetector.NewFromConfig(*opts.Config)
	}

	var resources []resource.Resource

	params := &frauddetector.GetEntityTypesInput{}
	paginator := frauddetector.NewGetEntityTypesPaginator(svc, params)

	for paginator.HasMorePages() {
		resp, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for i := range resp.EntityTypes {
			item := &resp.EntityTypes[i]
			resources = append(resources, &FraudDetectorEntityType{
				svc:       svc,
				Name:      item.Name,
				ARN:       item.Arn,
				CreatedAt: item.CreatedTime,
			})
		}
	}

	return resources, nil
}

// FraudDetectorEntityType represents a Fraud Detector entity type.
type FraudDetectorEntityType struct {
	svc       FraudDetectorEntityTypeClient
	Name      *string
	ARN       *string
	CreatedAt *string
}

func (r *FraudDetectorEntityType) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteEntityType(ctx, &frauddetector.DeleteEntityTypeInput{
		Name: r.Name,
	})
	return err
}

func (r *FraudDetectorEntityType) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *FraudDetectorEntityType) String() string {
	return aws.ToString(r.Name)
}
