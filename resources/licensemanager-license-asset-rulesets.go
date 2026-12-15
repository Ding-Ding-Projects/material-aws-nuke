package resources

import (
	"context"

	"github.com/aws/aws-sdk-go-v2/service/licensemanager"

	"github.com/ekristen/libnuke/pkg/registry"
	"github.com/ekristen/libnuke/pkg/resource"
	"github.com/ekristen/libnuke/pkg/types"

	"github.com/ekristen/aws-nuke/v3/pkg/nuke"
)

const LicenseManagerLicenseAssetRulesetResource = "LicenseManagerLicenseAssetRuleset"

// LicenseManagerLicenseAssetRulesetClient is the interface for the licensemanager operations used by the
// LicenseManagerLicenseAssetRuleset lister and resource. It exists so the List and Remove paths can be
// exercised with a mock.
type LicenseManagerLicenseAssetRulesetClient interface {
	ListLicenseAssetRulesets(ctx context.Context, params *licensemanager.ListLicenseAssetRulesetsInput,
		optFns ...func(*licensemanager.Options)) (*licensemanager.ListLicenseAssetRulesetsOutput, error)
	DeleteLicenseAssetRuleset(ctx context.Context, params *licensemanager.DeleteLicenseAssetRulesetInput,
		optFns ...func(*licensemanager.Options)) (*licensemanager.DeleteLicenseAssetRulesetOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     LicenseManagerLicenseAssetRulesetResource,
		Scope:    nuke.Account,
		Resource: &LicenseManagerLicenseAssetRuleset{},
		Lister:   &LicenseManagerLicenseAssetRulesetLister{},
		DependsOn: []string{
			LicenseManagerLicenseAssetGroupResource,
		},
	})
}

type LicenseManagerLicenseAssetRulesetLister struct {
	mockSvc LicenseManagerLicenseAssetRulesetClient
}

func (l *LicenseManagerLicenseAssetRulesetLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc LicenseManagerLicenseAssetRulesetClient
	if l.mockSvc != nil {
		svc = l.mockSvc
	} else {
		svc = licensemanager.NewFromConfig(*opts.Config)
	}

	var resources []resource.Resource

	params := &licensemanager.ListLicenseAssetRulesetsInput{}

	for {
		resp, err := svc.ListLicenseAssetRulesets(ctx, params)
		if err != nil {
			return nil, err
		}

		for i := range resp.LicenseAssetRulesets {
			item := &resp.LicenseAssetRulesets[i]
			resources = append(resources, &LicenseManagerLicenseAssetRuleset{
				svc:         svc,
				ARN:         item.LicenseAssetRulesetArn,
				Name:        item.Name,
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

type LicenseManagerLicenseAssetRuleset struct {
	svc         LicenseManagerLicenseAssetRulesetClient
	ARN         *string
	Name        *string
	Description *string
}

func (r *LicenseManagerLicenseAssetRuleset) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteLicenseAssetRuleset(ctx, &licensemanager.DeleteLicenseAssetRulesetInput{
		LicenseAssetRulesetArn: r.ARN,
	})
	return err
}

func (r *LicenseManagerLicenseAssetRuleset) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *LicenseManagerLicenseAssetRuleset) String() string {
	if r.Name != nil {
		return *r.Name
	}
	return *r.ARN
}
