package resources

import (
	"context"

	"github.com/aws/aws-sdk-go-v2/service/licensemanager"

	"github.com/ekristen/libnuke/pkg/registry"
	"github.com/ekristen/libnuke/pkg/resource"
	"github.com/ekristen/libnuke/pkg/types"

	"github.com/ekristen/aws-nuke/v3/pkg/nuke"
)

const LicenseManagerLicenseConfigurationResource = "LicenseManagerLicenseConfiguration"

// LicenseManagerLicenseConfigurationClient is the interface for the licensemanager operations used by the
// LicenseManagerLicenseConfiguration lister and resource. It exists so the List and Remove paths can be
// exercised with a mock.
type LicenseManagerLicenseConfigurationClient interface {
	ListLicenseConfigurations(ctx context.Context, params *licensemanager.ListLicenseConfigurationsInput,
		optFns ...func(*licensemanager.Options)) (*licensemanager.ListLicenseConfigurationsOutput, error)
	DeleteLicenseConfiguration(ctx context.Context, params *licensemanager.DeleteLicenseConfigurationInput,
		optFns ...func(*licensemanager.Options)) (*licensemanager.DeleteLicenseConfigurationOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     LicenseManagerLicenseConfigurationResource,
		Scope:    nuke.Account,
		Resource: &LicenseManagerLicenseConfiguration{},
		Lister:   &LicenseManagerLicenseConfigurationLister{},
	})
}

type LicenseManagerLicenseConfigurationLister struct {
	mockSvc LicenseManagerLicenseConfigurationClient
}

func (l *LicenseManagerLicenseConfigurationLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc LicenseManagerLicenseConfigurationClient
	if l.mockSvc != nil {
		svc = l.mockSvc
	} else {
		svc = licensemanager.NewFromConfig(*opts.Config)
	}

	var resources []resource.Resource

	params := &licensemanager.ListLicenseConfigurationsInput{}

	for {
		resp, err := svc.ListLicenseConfigurations(ctx, params)
		if err != nil {
			return nil, err
		}

		for i := range resp.LicenseConfigurations {
			item := &resp.LicenseConfigurations[i]
			resources = append(resources, &LicenseManagerLicenseConfiguration{
				svc:            svc,
				ID:             item.LicenseConfigurationId,
				Name:           item.Name,
				ARN:            item.LicenseConfigurationArn,
				Status:         item.Status,
				CountingType:   string(item.LicenseCountingType),
				Description:    item.Description,
				OwnerAccountID: item.OwnerAccountId,
			})
		}

		if resp.NextToken == nil || *resp.NextToken == "" {
			break
		}
		params.NextToken = resp.NextToken
	}

	return resources, nil
}

type LicenseManagerLicenseConfiguration struct {
	svc            LicenseManagerLicenseConfigurationClient
	ID             *string
	Name           *string
	ARN            *string
	Status         *string
	CountingType   string
	Description    *string
	OwnerAccountID *string
}

func (r *LicenseManagerLicenseConfiguration) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteLicenseConfiguration(ctx, &licensemanager.DeleteLicenseConfigurationInput{
		LicenseConfigurationArn: r.ARN,
	})
	return err
}

func (r *LicenseManagerLicenseConfiguration) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *LicenseManagerLicenseConfiguration) String() string {
	if r.Name != nil {
		return *r.Name
	}
	return *r.ID
}
