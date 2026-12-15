package resources

import (
	"context"

	"github.com/gotidy/ptr"

	"github.com/aws/aws-sdk-go-v2/service/licensemanager"

	"github.com/ekristen/libnuke/pkg/registry"
	"github.com/ekristen/libnuke/pkg/resource"
	"github.com/ekristen/libnuke/pkg/types"

	"github.com/ekristen/aws-nuke/v3/pkg/nuke"
)

const LicenseManagerReportGeneratorResource = "LicenseManagerReportGenerator"

// LicenseManagerReportGeneratorClient is the interface for the licensemanager operations used by the
// LicenseManagerReportGenerator lister and resource. It exists so the List and Remove paths can be
// exercised with a mock.
type LicenseManagerReportGeneratorClient interface {
	ListLicenseManagerReportGenerators(ctx context.Context, params *licensemanager.ListLicenseManagerReportGeneratorsInput,
		optFns ...func(*licensemanager.Options)) (*licensemanager.ListLicenseManagerReportGeneratorsOutput, error)
	DeleteLicenseManagerReportGenerator(ctx context.Context, params *licensemanager.DeleteLicenseManagerReportGeneratorInput,
		optFns ...func(*licensemanager.Options)) (*licensemanager.DeleteLicenseManagerReportGeneratorOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     LicenseManagerReportGeneratorResource,
		Scope:    nuke.Account,
		Resource: &LicenseManagerReportGenerator{},
		Lister:   &LicenseManagerReportGeneratorLister{},
	})
}

type LicenseManagerReportGeneratorLister struct {
	mockSvc LicenseManagerReportGeneratorClient
}

func (l *LicenseManagerReportGeneratorLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc LicenseManagerReportGeneratorClient
	if l.mockSvc != nil {
		svc = l.mockSvc
	} else {
		svc = licensemanager.NewFromConfig(*opts.Config)
	}

	var resources []resource.Resource

	params := &licensemanager.ListLicenseManagerReportGeneratorsInput{}

	for {
		resp, err := svc.ListLicenseManagerReportGenerators(ctx, params)
		if err != nil {
			return nil, err
		}

		for i := range resp.ReportGenerators {
			item := &resp.ReportGenerators[i]
			tags := make(map[string]string)
			for _, tag := range item.Tags {
				tags[ptr.ToString(tag.Key)] = ptr.ToString(tag.Value)
			}

			resources = append(resources, &LicenseManagerReportGenerator{
				svc:         svc,
				ARN:         item.LicenseManagerReportGeneratorArn,
				Name:        item.ReportGeneratorName,
				Description: item.Description,
				CreatedAt:   item.CreateTime,
				Tags:        tags,
			})
		}

		if resp.NextToken == nil || *resp.NextToken == "" {
			break
		}
		params.NextToken = resp.NextToken
	}

	return resources, nil
}

type LicenseManagerReportGenerator struct {
	svc         LicenseManagerReportGeneratorClient
	ARN         *string
	Name        *string
	Description *string
	CreatedAt   *string
	Tags        map[string]string
}

func (r *LicenseManagerReportGenerator) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteLicenseManagerReportGenerator(ctx, &licensemanager.DeleteLicenseManagerReportGeneratorInput{
		LicenseManagerReportGeneratorArn: r.ARN,
	})
	return err
}

func (r *LicenseManagerReportGenerator) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *LicenseManagerReportGenerator) String() string {
	if r.Name != nil {
		return *r.Name
	}
	return *r.ARN
}
