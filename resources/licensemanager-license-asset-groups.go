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

const LicenseManagerLicenseAssetGroupResource = "LicenseManagerLicenseAssetGroup"

// LicenseManagerLicenseAssetGroupClient is the interface for the licensemanager operations used by the
// LicenseManagerLicenseAssetGroup lister and resource. It exists so the List and Remove paths can be
// exercised with a mock.
type LicenseManagerLicenseAssetGroupClient interface {
	ListLicenseAssetGroups(ctx context.Context, params *licensemanager.ListLicenseAssetGroupsInput,
		optFns ...func(*licensemanager.Options)) (*licensemanager.ListLicenseAssetGroupsOutput, error)
	DeleteLicenseAssetGroup(ctx context.Context, params *licensemanager.DeleteLicenseAssetGroupInput,
		optFns ...func(*licensemanager.Options)) (*licensemanager.DeleteLicenseAssetGroupOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     LicenseManagerLicenseAssetGroupResource,
		Scope:    nuke.Account,
		Resource: &LicenseManagerLicenseAssetGroup{},
		Lister:   &LicenseManagerLicenseAssetGroupLister{},
	})
}

type LicenseManagerLicenseAssetGroupLister struct {
	mockSvc LicenseManagerLicenseAssetGroupClient
}

func (l *LicenseManagerLicenseAssetGroupLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc LicenseManagerLicenseAssetGroupClient
	if l.mockSvc != nil {
		svc = l.mockSvc
	} else {
		svc = licensemanager.NewFromConfig(*opts.Config)
	}

	var resources []resource.Resource

	params := &licensemanager.ListLicenseAssetGroupsInput{}

	for {
		resp, err := svc.ListLicenseAssetGroups(ctx, params)
		if err != nil {
			return nil, err
		}

		for i := range resp.LicenseAssetGroups {
			item := &resp.LicenseAssetGroups[i]
			resources = append(resources, &LicenseManagerLicenseAssetGroup{
				svc:         svc,
				ARN:         item.LicenseAssetGroupArn,
				Name:        item.Name,
				Status:      string(item.Status),
				Description: item.Description,
			})
		}

		if resp.NextToken == nil || *resp.NextToken == "" {
			break
		}
		params.NextToken = resp.NextToken
	}

	return resources, nil
}

type LicenseManagerLicenseAssetGroup struct {
	svc         LicenseManagerLicenseAssetGroupClient
	ARN         *string
	Name        *string
	Status      string
	Description *string
}

func (r *LicenseManagerLicenseAssetGroup) Filter() error {
	if r.Status == string(licensemanagertypes.LicenseAssetGroupStatusDeleted) {
		return fmt.Errorf("already deleted")
	}
	return nil
}

func (r *LicenseManagerLicenseAssetGroup) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteLicenseAssetGroup(ctx, &licensemanager.DeleteLicenseAssetGroupInput{
		LicenseAssetGroupArn: r.ARN,
	})
	return err
}

func (r *LicenseManagerLicenseAssetGroup) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *LicenseManagerLicenseAssetGroup) String() string {
	if r.Name != nil {
		return *r.Name
	}
	return *r.ARN
}
