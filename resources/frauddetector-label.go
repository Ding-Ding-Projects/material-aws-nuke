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

const FraudDetectorLabelResource = "FraudDetectorLabel"

// FraudDetectorLabelClient is the interface for the frauddetector operations used by the Fraud Detector label
// lister and resource. It exists so the List and Remove paths can be exercised with a mock.
type FraudDetectorLabelClient interface {
	GetLabels(ctx context.Context, params *frauddetector.GetLabelsInput,
		optFns ...func(*frauddetector.Options)) (*frauddetector.GetLabelsOutput, error)
	DeleteLabel(ctx context.Context, params *frauddetector.DeleteLabelInput,
		optFns ...func(*frauddetector.Options)) (*frauddetector.DeleteLabelOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     FraudDetectorLabelResource,
		Scope:    nuke.Account,
		Resource: &FraudDetectorLabel{},
		Lister:   &FraudDetectorLabelLister{},
		DependsOn: []string{
			FraudDetectorEventTypeResource,
			FraudDetectorModelResource,
		},
	})
}

type FraudDetectorLabelLister struct {
	mockSvc FraudDetectorLabelClient
}

func (l *FraudDetectorLabelLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc FraudDetectorLabelClient
	if l.mockSvc != nil {
		svc = l.mockSvc
	} else {
		svc = frauddetector.NewFromConfig(*opts.Config)
	}

	var resources []resource.Resource

	params := &frauddetector.GetLabelsInput{}
	paginator := frauddetector.NewGetLabelsPaginator(svc, params)

	for paginator.HasMorePages() {
		resp, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for i := range resp.Labels {
			item := &resp.Labels[i]
			resources = append(resources, &FraudDetectorLabel{
				svc:       svc,
				Name:      item.Name,
				ARN:       item.Arn,
				CreatedAt: item.CreatedTime,
			})
		}
	}

	return resources, nil
}

// FraudDetectorLabel represents a Fraud Detector label.
type FraudDetectorLabel struct {
	svc       FraudDetectorLabelClient
	Name      *string
	ARN       *string
	CreatedAt *string
}

func (r *FraudDetectorLabel) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteLabel(ctx, &frauddetector.DeleteLabelInput{
		Name: r.Name,
	})
	return err
}

func (r *FraudDetectorLabel) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *FraudDetectorLabel) String() string {
	return aws.ToString(r.Name)
}
