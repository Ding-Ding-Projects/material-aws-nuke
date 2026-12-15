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

const FraudDetectorListResource = "FraudDetectorList"

// FraudDetectorListClient is the interface for the frauddetector operations used by the Fraud Detector list
// lister and resource. It exists so the List and Remove paths can be exercised with a mock.
type FraudDetectorListClient interface {
	GetListsMetadata(ctx context.Context, params *frauddetector.GetListsMetadataInput,
		optFns ...func(*frauddetector.Options)) (*frauddetector.GetListsMetadataOutput, error)
	DeleteList(ctx context.Context, params *frauddetector.DeleteListInput,
		optFns ...func(*frauddetector.Options)) (*frauddetector.DeleteListOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     FraudDetectorListResource,
		Scope:    nuke.Account,
		Resource: &FraudDetectorList{},
		Lister:   &FraudDetectorListLister{},
		DependsOn: []string{
			FraudDetectorRuleResource,
		},
	})
}

type FraudDetectorListLister struct {
	mockSvc FraudDetectorListClient
}

func (l *FraudDetectorListLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc FraudDetectorListClient
	if l.mockSvc != nil {
		svc = l.mockSvc
	} else {
		svc = frauddetector.NewFromConfig(*opts.Config)
	}

	var resources []resource.Resource

	params := &frauddetector.GetListsMetadataInput{}
	paginator := frauddetector.NewGetListsMetadataPaginator(svc, params)

	for paginator.HasMorePages() {
		resp, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for i := range resp.Lists {
			item := &resp.Lists[i]
			resources = append(resources, &FraudDetectorList{
				svc:          svc,
				Name:         item.Name,
				ARN:          item.Arn,
				VariableType: item.VariableType,
				CreatedAt:    item.CreatedTime,
			})
		}
	}

	return resources, nil
}

// FraudDetectorList represents a Fraud Detector list.
type FraudDetectorList struct {
	svc          FraudDetectorListClient
	Name         *string
	ARN          *string
	VariableType *string
	CreatedAt    *string
}

func (r *FraudDetectorList) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteList(ctx, &frauddetector.DeleteListInput{
		Name: r.Name,
	})
	return err
}

func (r *FraudDetectorList) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *FraudDetectorList) String() string {
	return aws.ToString(r.Name)
}
