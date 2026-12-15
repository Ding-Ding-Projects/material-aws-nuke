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

const FraudDetectorVariableResource = "FraudDetectorVariable"

// FraudDetectorVariableClient is the interface for the frauddetector operations used by the Fraud Detector
// variable lister and resource. It exists so the List and Remove paths can be exercised with a mock.
type FraudDetectorVariableClient interface {
	GetVariables(ctx context.Context, params *frauddetector.GetVariablesInput,
		optFns ...func(*frauddetector.Options)) (*frauddetector.GetVariablesOutput, error)
	DeleteVariable(ctx context.Context, params *frauddetector.DeleteVariableInput,
		optFns ...func(*frauddetector.Options)) (*frauddetector.DeleteVariableOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     FraudDetectorVariableResource,
		Scope:    nuke.Account,
		Resource: &FraudDetectorVariable{},
		Lister:   &FraudDetectorVariableLister{},
		DependsOn: []string{
			FraudDetectorEventTypeResource,
			FraudDetectorRuleResource,
		},
	})
}

type FraudDetectorVariableLister struct {
	mockSvc FraudDetectorVariableClient
}

func (l *FraudDetectorVariableLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc FraudDetectorVariableClient
	if l.mockSvc != nil {
		svc = l.mockSvc
	} else {
		svc = frauddetector.NewFromConfig(*opts.Config)
	}

	var resources []resource.Resource

	params := &frauddetector.GetVariablesInput{}
	paginator := frauddetector.NewGetVariablesPaginator(svc, params)

	for paginator.HasMorePages() {
		resp, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for i := range resp.Variables {
			item := &resp.Variables[i]
			resources = append(resources, &FraudDetectorVariable{
				svc:        svc,
				Name:       item.Name,
				ARN:        item.Arn,
				DataType:   string(item.DataType),
				DataSource: string(item.DataSource),
				CreatedAt:  item.CreatedTime,
			})
		}
	}

	return resources, nil
}

// FraudDetectorVariable represents a Fraud Detector variable.
type FraudDetectorVariable struct {
	svc        FraudDetectorVariableClient
	Name       *string
	ARN        *string
	DataType   string
	DataSource string
	CreatedAt  *string
}

func (r *FraudDetectorVariable) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteVariable(ctx, &frauddetector.DeleteVariableInput{
		Name: r.Name,
	})
	return err
}

func (r *FraudDetectorVariable) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *FraudDetectorVariable) String() string {
	return aws.ToString(r.Name)
}
