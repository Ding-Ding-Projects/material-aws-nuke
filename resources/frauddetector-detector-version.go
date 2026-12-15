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

const FraudDetectorDetectorVersionResource = "FraudDetectorDetectorVersion"

// FraudDetectorDetectorVersionClient is the interface for the frauddetector operations used by the Fraud
// Detector detector version lister and resource. It exists so the List and Remove paths can be exercised with a
// mock.
type FraudDetectorDetectorVersionClient interface {
	GetDetectors(ctx context.Context, params *frauddetector.GetDetectorsInput,
		optFns ...func(*frauddetector.Options)) (*frauddetector.GetDetectorsOutput, error)
	DescribeDetector(ctx context.Context, params *frauddetector.DescribeDetectorInput,
		optFns ...func(*frauddetector.Options)) (*frauddetector.DescribeDetectorOutput, error)
	UpdateDetectorVersionStatus(ctx context.Context, params *frauddetector.UpdateDetectorVersionStatusInput,
		optFns ...func(*frauddetector.Options)) (*frauddetector.UpdateDetectorVersionStatusOutput, error)
	DeleteDetectorVersion(ctx context.Context, params *frauddetector.DeleteDetectorVersionInput,
		optFns ...func(*frauddetector.Options)) (*frauddetector.DeleteDetectorVersionOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     FraudDetectorDetectorVersionResource,
		Scope:    nuke.Account,
		Resource: &FraudDetectorDetectorVersion{},
		Lister:   &FraudDetectorDetectorVersionLister{},
	})
}

type FraudDetectorDetectorVersionLister struct {
	mockSvc FraudDetectorDetectorVersionClient
}

func (l *FraudDetectorDetectorVersionLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc FraudDetectorDetectorVersionClient
	if l.mockSvc != nil {
		svc = l.mockSvc
	} else {
		svc = frauddetector.NewFromConfig(*opts.Config)
	}

	var resources []resource.Resource

	var parents []string

	parentParams := &frauddetector.GetDetectorsInput{}
	parentPaginator := frauddetector.NewGetDetectorsPaginator(svc, parentParams)
	for parentPaginator.HasMorePages() {
		parentPage, err := parentPaginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}
		for i := range parentPage.Detectors {
			p := &parentPage.Detectors[i]
			parents = append(parents, aws.ToString(p.DetectorId))
		}
	}

	for _, parent := range parents {
		params := &frauddetector.DescribeDetectorInput{
			DetectorId: aws.String(parent),
		}

		for {
			resp, err := svc.DescribeDetector(ctx, params)
			if err != nil {
				return nil, err
			}

			for i := range resp.DetectorVersionSummaries {
				item := &resp.DetectorVersionSummaries[i]
				resources = append(resources, &FraudDetectorDetectorVersion{
					svc:           svc,
					DetectorID:    aws.String(parent),
					VersionID:     item.DetectorVersionId,
					Status:        string(item.Status),
					LastUpdatedAt: item.LastUpdatedTime,
				})
			}

			if resp.NextToken == nil || *resp.NextToken == "" {
				break
			}
			params.NextToken = resp.NextToken
		}
	}

	return resources, nil
}

// FraudDetectorDetectorVersion represents a Fraud Detector detector version.
type FraudDetectorDetectorVersion struct {
	svc           FraudDetectorDetectorVersionClient
	DetectorID    *string
	VersionID     *string
	Status        string
	LastUpdatedAt *string
}

func (r *FraudDetectorDetectorVersion) Remove(ctx context.Context) error {
	// Active detector versions cannot be deleted, so deactivate the version first.
	if r.Status == string(frauddetectortypes.DetectorVersionStatusActive) {
		_, err := r.svc.UpdateDetectorVersionStatus(ctx, &frauddetector.UpdateDetectorVersionStatusInput{
			DetectorId:        r.DetectorID,
			DetectorVersionId: r.VersionID,
			Status:            frauddetectortypes.DetectorVersionStatusInactive,
		})
		if err != nil {
			return err
		}
		r.Status = string(frauddetectortypes.DetectorVersionStatusInactive)
	}

	_, err := r.svc.DeleteDetectorVersion(ctx, &frauddetector.DeleteDetectorVersionInput{
		DetectorId:        r.DetectorID,
		DetectorVersionId: r.VersionID,
	})
	return err
}

func (r *FraudDetectorDetectorVersion) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *FraudDetectorDetectorVersion) String() string {
	return aws.ToString(r.DetectorID) + ":" + aws.ToString(r.VersionID)
}
