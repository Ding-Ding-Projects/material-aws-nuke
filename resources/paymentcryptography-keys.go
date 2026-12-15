package resources

import (
	"context"
	"fmt"

	"github.com/gotidy/ptr"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/paymentcryptography"
	paymentcryptographytypes "github.com/aws/aws-sdk-go-v2/service/paymentcryptography/types"

	"github.com/ekristen/libnuke/pkg/registry"
	"github.com/ekristen/libnuke/pkg/resource"
	"github.com/ekristen/libnuke/pkg/types"

	"github.com/ekristen/aws-nuke/v3/pkg/nuke"
)

const PaymentCryptographyKeyResource = "PaymentCryptographyKey"

// PaymentCryptographyKeyClient is the interface for the paymentcryptography operations
// that the PaymentCryptographyKey lister and resource use. It exists so the List and Remove paths
// can be exercised with a mock.
type PaymentCryptographyKeyClient interface {
	ListKeys(ctx context.Context,
		params *paymentcryptography.ListKeysInput, optFns ...func(*paymentcryptography.Options),
	) (*paymentcryptography.ListKeysOutput, error)
	ListTagsForResource(ctx context.Context,
		params *paymentcryptography.ListTagsForResourceInput, optFns ...func(*paymentcryptography.Options),
	) (*paymentcryptography.ListTagsForResourceOutput, error)
	DeleteKey(ctx context.Context,
		params *paymentcryptography.DeleteKeyInput, optFns ...func(*paymentcryptography.Options),
	) (*paymentcryptography.DeleteKeyOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     PaymentCryptographyKeyResource,
		Scope:    nuke.Account,
		Resource: &PaymentCryptographyKey{},
		Lister:   &PaymentCryptographyKeyLister{},
	})
}

type PaymentCryptographyKeyLister struct {
	mockSvc PaymentCryptographyKeyClient
}

// List returns the Payment Cryptography keys. Removal schedules the key for deletion after the
// default seven day waiting period; keys that are already pending deletion are filtered.
func (l *PaymentCryptographyKeyLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc PaymentCryptographyKeyClient
	if l.mockSvc != nil {
		svc = l.mockSvc
	} else {
		svc = paymentcryptography.NewFromConfig(*opts.Config)
	}

	var resources []resource.Resource

	paginator := paymentcryptography.NewListKeysPaginator(svc, &paymentcryptography.ListKeysInput{
		MaxResults: aws.Int32(100),
	})

	for paginator.HasMorePages() {
		resp, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for i := range resp.Keys {
			item := &resp.Keys[i]
			newResource := &PaymentCryptographyKey{
				svc:                svc,
				ARN:                item.KeyArn,
				State:              string(item.KeyState),
				Enabled:            item.Enabled,
				Exportable:         item.Exportable,
				KeyCheckValue:      item.KeyCheckValue,
				MultiRegionKeyType: string(item.MultiRegionKeyType),
				PrimaryRegion:      item.PrimaryRegion,
			}

			if newResource.ARN != nil {
				tagsResp, err := svc.ListTagsForResource(ctx, &paymentcryptography.ListTagsForResourceInput{
					ResourceArn: newResource.ARN,
				})
				if err != nil {
					opts.Logger.WithError(err).Warnf("unable to fetch tags for PaymentCryptographyKey: %s", *newResource.ARN)
				} else {
					newResource.Tags = make(map[string]string)
					for _, tag := range tagsResp.Tags {
						newResource.Tags[ptr.ToString(tag.Key)] = ptr.ToString(tag.Value)
					}
				}
			}

			resources = append(resources, newResource)
		}
	}

	return resources, nil
}

type PaymentCryptographyKey struct {
	svc                PaymentCryptographyKeyClient
	ARN                *string
	State              string
	Enabled            *bool
	Exportable         *bool
	KeyCheckValue      *string
	MultiRegionKeyType string
	PrimaryRegion      *string
	Tags               map[string]string
}

func (r *PaymentCryptographyKey) Filter() error {
	if r.State == string(paymentcryptographytypes.KeyStateDeletePending) ||
		r.State == string(paymentcryptographytypes.KeyStateDeleteComplete) {
		return fmt.Errorf("key is already scheduled for deletion")
	}

	if r.MultiRegionKeyType == string(paymentcryptographytypes.MultiRegionKeyTypeReplica) {
		return fmt.Errorf("replica keys are removed by deleting the primary key")
	}

	return nil
}

func (r *PaymentCryptographyKey) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteKey(ctx, &paymentcryptography.DeleteKeyInput{
		KeyIdentifier:   r.ARN,
		DeleteKeyInDays: aws.Int32(7),
	})
	return err
}

func (r *PaymentCryptographyKey) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *PaymentCryptographyKey) String() string {
	return ptr.ToString(r.ARN)
}
