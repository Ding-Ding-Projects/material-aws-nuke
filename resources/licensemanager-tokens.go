package resources

import (
	"context"

	"github.com/aws/aws-sdk-go-v2/service/licensemanager"

	"github.com/ekristen/libnuke/pkg/registry"
	"github.com/ekristen/libnuke/pkg/resource"
	"github.com/ekristen/libnuke/pkg/types"

	"github.com/ekristen/aws-nuke/v3/pkg/nuke"
)

const LicenseManagerTokenResource = "LicenseManagerToken"

// LicenseManagerTokenClient is the interface for the licensemanager operations used by the
// LicenseManagerToken lister and resource. It exists so the List and Remove paths can be
// exercised with a mock.
type LicenseManagerTokenClient interface {
	ListTokens(ctx context.Context, params *licensemanager.ListTokensInput,
		optFns ...func(*licensemanager.Options)) (*licensemanager.ListTokensOutput, error)
	DeleteToken(ctx context.Context, params *licensemanager.DeleteTokenInput,
		optFns ...func(*licensemanager.Options)) (*licensemanager.DeleteTokenOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     LicenseManagerTokenResource,
		Scope:    nuke.Account,
		Resource: &LicenseManagerToken{},
		Lister:   &LicenseManagerTokenLister{},
	})
}

type LicenseManagerTokenLister struct {
	mockSvc LicenseManagerTokenClient
}

func (l *LicenseManagerTokenLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc LicenseManagerTokenClient
	if l.mockSvc != nil {
		svc = l.mockSvc
	} else {
		svc = licensemanager.NewFromConfig(*opts.Config)
	}

	var resources []resource.Resource

	params := &licensemanager.ListTokensInput{}

	for {
		resp, err := svc.ListTokens(ctx, params)
		if err != nil {
			return nil, err
		}

		for i := range resp.Tokens {
			item := &resp.Tokens[i]
			resources = append(resources, &LicenseManagerToken{
				svc:            svc,
				ID:             item.TokenId,
				LicenseARN:     item.LicenseArn,
				Status:         item.Status,
				TokenType:      item.TokenType,
				ExpirationTime: item.ExpirationTime,
			})
		}

		if resp.NextToken == nil || *resp.NextToken == "" {
			break
		}
		params.NextToken = resp.NextToken
	}

	return resources, nil
}

type LicenseManagerToken struct {
	svc            LicenseManagerTokenClient
	ID             *string
	LicenseARN     *string
	Status         *string
	TokenType      *string
	ExpirationTime *string
}

func (r *LicenseManagerToken) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteToken(ctx, &licensemanager.DeleteTokenInput{
		TokenId: r.ID,
	})
	return err
}

func (r *LicenseManagerToken) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *LicenseManagerToken) String() string {
	return *r.ID
}
