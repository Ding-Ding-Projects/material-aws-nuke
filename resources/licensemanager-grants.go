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

const LicenseManagerGrantResource = "LicenseManagerGrant"

// LicenseManagerGrantClient is the interface for the licensemanager operations used by the
// LicenseManagerGrant lister and resource. It exists so the List and Remove paths can be
// exercised with a mock.
type LicenseManagerGrantClient interface {
	ListDistributedGrants(ctx context.Context, params *licensemanager.ListDistributedGrantsInput,
		optFns ...func(*licensemanager.Options)) (*licensemanager.ListDistributedGrantsOutput, error)
	DeleteGrant(ctx context.Context, params *licensemanager.DeleteGrantInput,
		optFns ...func(*licensemanager.Options)) (*licensemanager.DeleteGrantOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     LicenseManagerGrantResource,
		Scope:    nuke.Account,
		Resource: &LicenseManagerGrant{},
		Lister:   &LicenseManagerGrantLister{},
	})
}

type LicenseManagerGrantLister struct {
	mockSvc LicenseManagerGrantClient
}

func (l *LicenseManagerGrantLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc LicenseManagerGrantClient
	if l.mockSvc != nil {
		svc = l.mockSvc
	} else {
		svc = licensemanager.NewFromConfig(*opts.Config)
	}

	var resources []resource.Resource

	params := &licensemanager.ListDistributedGrantsInput{}

	for {
		resp, err := svc.ListDistributedGrants(ctx, params)
		if err != nil {
			return nil, err
		}

		for i := range resp.Grants {
			item := &resp.Grants[i]
			resources = append(resources, &LicenseManagerGrant{
				svc:                 svc,
				region:              opts.Region.Name,
				ARN:                 item.GrantArn,
				Name:                item.GrantName,
				Status:              string(item.GrantStatus),
				Version:             item.Version,
				LicenseARN:          item.LicenseArn,
				GranteePrincipalARN: item.GranteePrincipalArn,
				HomeRegion:          item.HomeRegion,
			})
		}

		if resp.NextToken == nil || *resp.NextToken == "" {
			break
		}
		params.NextToken = resp.NextToken
	}

	return resources, nil
}

type LicenseManagerGrant struct {
	svc                 LicenseManagerGrantClient
	region              string
	ARN                 *string
	Name                *string
	Status              string
	Version             *string
	LicenseARN          *string
	GranteePrincipalARN *string
	HomeRegion          *string
}

func (r *LicenseManagerGrant) Filter() error {
	if r.Status == string(licensemanagertypes.GrantStatusDeleted) || r.Status == string(licensemanagertypes.GrantStatusPendingDelete) {
		return fmt.Errorf("already deleted")
	}
	// A grant can only be deleted in its home Region; skip the copy seen from other Regions.
	if r.HomeRegion != nil && r.region != "" && *r.HomeRegion != r.region {
		return fmt.Errorf("grant is managed in its home region %s", *r.HomeRegion)
	}
	return nil
}

func (r *LicenseManagerGrant) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteGrant(ctx, &licensemanager.DeleteGrantInput{
		GrantArn: r.ARN,
		Version:  r.Version,
	})
	return err
}

func (r *LicenseManagerGrant) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *LicenseManagerGrant) String() string {
	if r.Name != nil {
		return *r.Name
	}
	return *r.ARN
}
