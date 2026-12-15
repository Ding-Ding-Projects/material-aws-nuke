package resources

import (
	"context"

	"github.com/gotidy/ptr"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/paymentcryptography"

	"github.com/ekristen/libnuke/pkg/registry"
	"github.com/ekristen/libnuke/pkg/resource"
	"github.com/ekristen/libnuke/pkg/types"

	"github.com/ekristen/aws-nuke/v3/pkg/nuke"
)

const PaymentCryptographyAliasResource = "PaymentCryptographyAlias"

// PaymentCryptographyAliasClient is the interface for the paymentcryptography operations
// that the PaymentCryptographyAlias lister and resource use. It exists so the List and Remove paths
// can be exercised with a mock.
type PaymentCryptographyAliasClient interface {
	ListAliases(ctx context.Context,
		params *paymentcryptography.ListAliasesInput, optFns ...func(*paymentcryptography.Options),
	) (*paymentcryptography.ListAliasesOutput, error)
	DeleteAlias(ctx context.Context,
		params *paymentcryptography.DeleteAliasInput, optFns ...func(*paymentcryptography.Options),
	) (*paymentcryptography.DeleteAliasOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     PaymentCryptographyAliasResource,
		Scope:    nuke.Account,
		Resource: &PaymentCryptographyAlias{},
		Lister:   &PaymentCryptographyAliasLister{},
	})
}

type PaymentCryptographyAliasLister struct {
	mockSvc PaymentCryptographyAliasClient
}

func (l *PaymentCryptographyAliasLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc PaymentCryptographyAliasClient
	if l.mockSvc != nil {
		svc = l.mockSvc
	} else {
		svc = paymentcryptography.NewFromConfig(*opts.Config)
	}

	var resources []resource.Resource

	paginator := paymentcryptography.NewListAliasesPaginator(svc, &paymentcryptography.ListAliasesInput{
		MaxResults: aws.Int32(100),
	})

	for paginator.HasMorePages() {
		resp, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for i := range resp.Aliases {
			item := &resp.Aliases[i]
			newResource := &PaymentCryptographyAlias{
				svc:    svc,
				Name:   item.AliasName,
				KeyARN: item.KeyArn,
			}

			resources = append(resources, newResource)
		}
	}

	return resources, nil
}

type PaymentCryptographyAlias struct {
	svc    PaymentCryptographyAliasClient
	Name   *string
	KeyARN *string
}

func (r *PaymentCryptographyAlias) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteAlias(ctx, &paymentcryptography.DeleteAliasInput{
		AliasName: r.Name,
	})
	return err
}

func (r *PaymentCryptographyAlias) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *PaymentCryptographyAlias) String() string {
	return ptr.ToString(r.Name)
}
