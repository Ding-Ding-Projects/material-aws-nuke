package resources

import (
	"context"
	"fmt"

	"github.com/aws/aws-sdk-go-v2/service/licensemanager"
	licensemanagertypes "github.com/aws/aws-sdk-go-v2/service/licensemanager/types"

	"github.com/ekristen/libnuke/pkg/registry"
	"github.com/ekristen/libnuke/pkg/resource"
	"github.com/ekristen/libnuke/pkg/types"

	"github.com/ekristen/aws-nuke/v3/pkg/nuke"
)

const LicenseManagerLicenseResource = "LicenseManagerLicense"

// LicenseManagerLicenseClient is the interface for the licensemanager operations used by the
// LicenseManagerLicense lister and resource. It exists so the List and Remove paths can be
// exercised with a mock.
type LicenseManagerLicenseClient interface {
	ListLicenses(ctx context.Context, params *licensemanager.ListLicensesInput,
		optFns ...func(*licensemanager.Options)) (*licensemanager.ListLicensesOutput, error)
	DeleteLicense(ctx context.Context, params *licensemanager.DeleteLicenseInput,
		optFns ...func(*licensemanager.Options)) (*licensemanager.DeleteLicenseOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     LicenseManagerLicenseResource,
		Scope:    nuke.Account,
		Resource: &LicenseManagerLicense{},
		Lister:   &LicenseManagerLicenseLister{},
		DependsOn: []string{
			LicenseManagerGrantResource,
			LicenseManagerTokenResource,
		},
	})
}

type LicenseManagerLicenseLister struct {
	mockSvc LicenseManagerLicenseClient
}

func (l *LicenseManagerLicenseLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc LicenseManagerLicenseClient
	if l.mockSvc != nil {
		svc = l.mockSvc
	} else {
		svc = licensemanager.NewFromConfig(*opts.Config)
	}

	var resources []resource.Resource

	params := &licensemanager.ListLicensesInput{}

	for {
		resp, err := svc.ListLicenses(ctx, params)
		if err != nil {
			return nil, err
		}

		for i := range resp.Licenses {
			item := &resp.Licenses[i]
			resources = append(resources, &LicenseManagerLicense{
				svc:         svc,
				region:      opts.Region.Name,
				ARN:         item.LicenseArn,
				Name:        item.LicenseName,
				ProductName: item.ProductName,
				ProductSKU:  item.ProductSKU,
				Status:      string(item.Status),
				Version:     item.Version,
				HomeRegion:  item.HomeRegion,
				Beneficiary: item.Beneficiary,
			})
		}

		if resp.NextToken == nil || *resp.NextToken == "" {
			break
		}
		params.NextToken = resp.NextToken
	}

	return resources, nil
}

type LicenseManagerLicense struct {
	svc         LicenseManagerLicenseClient
	region      string
	ARN         *string
	Name        *string
	ProductName *string
	ProductSKU  *string
	Status      string
	Version     *string
	HomeRegion  *string
	Beneficiary *string
}

func (r *LicenseManagerLicense) Filter() error {
	if r.Status == string(licensemanagertypes.LicenseStatusDeleted) || r.Status == string(licensemanagertypes.LicenseStatusPendingDelete) {
		return fmt.Errorf("already deleted")
	}
	// A license can only be deleted in its home Region; skip the copy seen from other Regions.
	if r.HomeRegion != nil && r.region != "" && *r.HomeRegion != r.region {
		return fmt.Errorf("license is managed in its home region %s", *r.HomeRegion)
	}
	return nil
}

func (r *LicenseManagerLicense) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteLicense(ctx, &licensemanager.DeleteLicenseInput{
		LicenseArn:    r.ARN,
		SourceVersion: r.Version,
	})
	return err
}

func (r *LicenseManagerLicense) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *LicenseManagerLicense) String() string {
	if r.Name != nil {
		return *r.Name
	}
	return *r.ARN
}
