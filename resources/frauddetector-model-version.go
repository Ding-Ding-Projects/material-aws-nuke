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

const FraudDetectorModelVersionResource = "FraudDetectorModelVersion"

// FraudDetectorModelVersionClient is the interface for the frauddetector operations used by the Fraud Detector
// model version lister and resource. It exists so the List and Remove paths can be exercised with a mock.
type FraudDetectorModelVersionClient interface {
	DescribeModelVersions(ctx context.Context, params *frauddetector.DescribeModelVersionsInput,
		optFns ...func(*frauddetector.Options)) (*frauddetector.DescribeModelVersionsOutput, error)
	UpdateModelVersionStatus(ctx context.Context, params *frauddetector.UpdateModelVersionStatusInput,
		optFns ...func(*frauddetector.Options)) (*frauddetector.UpdateModelVersionStatusOutput, error)
	DeleteModelVersion(ctx context.Context, params *frauddetector.DeleteModelVersionInput,
		optFns ...func(*frauddetector.Options)) (*frauddetector.DeleteModelVersionOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     FraudDetectorModelVersionResource,
		Scope:    nuke.Account,
		Resource: &FraudDetectorModelVersion{},
		Lister:   &FraudDetectorModelVersionLister{},
		DependsOn: []string{
			FraudDetectorDetectorVersionResource,
		},
	})
}

type FraudDetectorModelVersionLister struct {
	mockSvc FraudDetectorModelVersionClient
}

func (l *FraudDetectorModelVersionLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc FraudDetectorModelVersionClient
	if l.mockSvc != nil {
		svc = l.mockSvc
	} else {
		svc = frauddetector.NewFromConfig(*opts.Config)
	}

	var resources []resource.Resource

	params := &frauddetector.DescribeModelVersionsInput{}
	paginator := frauddetector.NewDescribeModelVersionsPaginator(svc, params)

	for paginator.HasMorePages() {
		resp, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for i := range resp.ModelVersionDetails {
			item := &resp.ModelVersionDetails[i]
			resources = append(resources, &FraudDetectorModelVersion{
				svc:           svc,
				ModelID:       item.ModelId,
				ModelType:     string(item.ModelType),
				VersionNumber: item.ModelVersionNumber,
				ARN:           item.Arn,
				Status:        item.Status,
				CreatedAt:     item.CreatedTime,
			})
		}
	}

	return resources, nil
}

// FraudDetectorModelVersion represents a Fraud Detector model version.
type FraudDetectorModelVersion struct {
	svc           FraudDetectorModelVersionClient
	ModelID       *string
	ModelType     string
	VersionNumber *string
	ARN           *string
	Status        *string
	CreatedAt     *string
}

func (r *FraudDetectorModelVersion) Remove(ctx context.Context) error {
	// Active model versions cannot be deleted, so deactivate the version first.
	if aws.ToString(r.Status) == string(frauddetectortypes.ModelVersionStatusActive) {
		_, err := r.svc.UpdateModelVersionStatus(ctx, &frauddetector.UpdateModelVersionStatusInput{
			ModelId:            r.ModelID,
			ModelType:          frauddetectortypes.ModelTypeEnum(r.ModelType),
			ModelVersionNumber: r.VersionNumber,
			Status:             frauddetectortypes.ModelVersionStatusInactive,
		})
		if err != nil {
			return err
		}
		r.Status = aws.String(string(frauddetectortypes.ModelVersionStatusInactive))
	}

	_, err := r.svc.DeleteModelVersion(ctx, &frauddetector.DeleteModelVersionInput{
		ModelId:            r.ModelID,
		ModelType:          frauddetectortypes.ModelTypeEnum(r.ModelType),
		ModelVersionNumber: r.VersionNumber,
	})
	return err
}

func (r *FraudDetectorModelVersion) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *FraudDetectorModelVersion) String() string {
	return aws.ToString(r.ModelID) + ":" + aws.ToString(r.VersionNumber)
}
