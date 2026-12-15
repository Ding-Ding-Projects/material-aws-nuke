package resources

import (
	"context"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/glacier"

	"github.com/ekristen/libnuke/pkg/registry"
	"github.com/ekristen/libnuke/pkg/resource"
	"github.com/ekristen/libnuke/pkg/types"

	"github.com/ekristen/aws-nuke/v3/pkg/nuke"
)

const GlacierVaultResource = "GlacierVault"

// glacierCurrentAccount is the account ID value that tells Glacier to use the account of the
// credentials that signed the request.
const glacierCurrentAccount = "-"

// GlacierVaultClient is the subset of the Glacier API used by the vault lister and resource.
type GlacierVaultClient interface {
	ListVaults(ctx context.Context, params *glacier.ListVaultsInput,
		optFns ...func(*glacier.Options)) (*glacier.ListVaultsOutput, error)
	DeleteVault(ctx context.Context, params *glacier.DeleteVaultInput,
		optFns ...func(*glacier.Options)) (*glacier.DeleteVaultOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     GlacierVaultResource,
		Scope:    nuke.Account,
		Resource: &GlacierVault{},
		Lister:   &GlacierVaultLister{},
	})
}

type GlacierVaultLister struct {
	mockSvc GlacierVaultClient
}

func (l *GlacierVaultLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc GlacierVaultClient
	if l.mockSvc != nil {
		svc = l.mockSvc
	} else {
		svc = glacier.NewFromConfig(*opts.Config)
	}

	var resources []resource.Resource

	paginator := glacier.NewListVaultsPaginator(svc, &glacier.ListVaultsInput{
		AccountId: aws.String(glacierCurrentAccount),
		Limit:     aws.Int32(50),
	})

	for paginator.HasMorePages() {
		resp, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for _, vault := range resp.VaultList {
			resources = append(resources, &GlacierVault{
				svc:              svc,
				Name:             vault.VaultName,
				ARN:              vault.VaultARN,
				CreationDate:     vault.CreationDate,
				NumberOfArchives: vault.NumberOfArchives,
				SizeInBytes:      vault.SizeInBytes,
			})
		}
	}

	return resources, nil
}

type GlacierVault struct {
	svc              GlacierVaultClient
	Name             *string
	ARN              *string
	CreationDate     *string
	NumberOfArchives int64
	SizeInBytes      int64
}

// Remove deletes the vault. Glacier only deletes a vault that held no archives at its last
// inventory and has had no writes since. Emptying a vault needs an inventory retrieval job that
// takes hours, so a vault that still holds archives fails here and must be emptied separately.
func (r *GlacierVault) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteVault(ctx, &glacier.DeleteVaultInput{
		AccountId: aws.String(glacierCurrentAccount),
		VaultName: r.Name,
	})
	return err
}

func (r *GlacierVault) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *GlacierVault) String() string {
	return *r.Name
}
