package resources

import (
	"context"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/verifiedpermissions"
	vptypes "github.com/aws/aws-sdk-go-v2/service/verifiedpermissions/types"

	"github.com/ekristen/libnuke/pkg/registry"
	"github.com/ekristen/libnuke/pkg/resource"
	libsettings "github.com/ekristen/libnuke/pkg/settings"
	"github.com/ekristen/libnuke/pkg/types"

	"github.com/ekristen/aws-nuke/v3/pkg/nuke"
)

const VerifiedPermissionsPolicyStoreResource = "VerifiedPermissionsPolicyStore"

// VerifiedPermissionsClient is the subset of the Amazon Verified Permissions API used by the policy
// store and policy store alias handlers.
type VerifiedPermissionsClient interface {
	ListPolicyStores(ctx context.Context, params *verifiedpermissions.ListPolicyStoresInput,
		optFns ...func(*verifiedpermissions.Options)) (*verifiedpermissions.ListPolicyStoresOutput, error)
	GetPolicyStore(ctx context.Context, params *verifiedpermissions.GetPolicyStoreInput,
		optFns ...func(*verifiedpermissions.Options)) (*verifiedpermissions.GetPolicyStoreOutput, error)
	UpdatePolicyStore(ctx context.Context, params *verifiedpermissions.UpdatePolicyStoreInput,
		optFns ...func(*verifiedpermissions.Options)) (*verifiedpermissions.UpdatePolicyStoreOutput, error)
	DeletePolicyStore(ctx context.Context, params *verifiedpermissions.DeletePolicyStoreInput,
		optFns ...func(*verifiedpermissions.Options)) (*verifiedpermissions.DeletePolicyStoreOutput, error)
	ListPolicyStoreAliases(ctx context.Context, params *verifiedpermissions.ListPolicyStoreAliasesInput,
		optFns ...func(*verifiedpermissions.Options)) (*verifiedpermissions.ListPolicyStoreAliasesOutput, error)
	DeletePolicyStoreAlias(ctx context.Context, params *verifiedpermissions.DeletePolicyStoreAliasInput,
		optFns ...func(*verifiedpermissions.Options)) (*verifiedpermissions.DeletePolicyStoreAliasOutput, error)
}

// newVerifiedPermissionsClient returns the mock when one is set, otherwise a real client.
func newVerifiedPermissionsClient(mockSvc VerifiedPermissionsClient, opts *nuke.ListerOpts) VerifiedPermissionsClient {
	if mockSvc != nil {
		return mockSvc
	}
	return verifiedpermissions.NewFromConfig(*opts.Config)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     VerifiedPermissionsPolicyStoreResource,
		Scope:    nuke.Account,
		Resource: &VerifiedPermissionsPolicyStore{},
		Lister:   &VerifiedPermissionsPolicyStoreLister{},
		Settings: []string{
			"DisableDeletionProtection",
		},
		DependsOn: []string{
			VerifiedPermissionsPolicyStoreAliasResource,
		},
	})
}

type VerifiedPermissionsPolicyStoreLister struct {
	mockSvc VerifiedPermissionsClient
}

// List returns every policy store. Policies, policy templates, identity sources and the schema live
// inside a policy store and are deleted together with it.
func (l *VerifiedPermissionsPolicyStoreLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)
	svc := newVerifiedPermissionsClient(l.mockSvc, opts)

	var resources []resource.Resource

	paginator := verifiedpermissions.NewListPolicyStoresPaginator(svc, &verifiedpermissions.ListPolicyStoresInput{
		MaxResults: aws.Int32(50),
	})

	for paginator.HasMorePages() {
		resp, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for i := range resp.PolicyStores {
			store := &resp.PolicyStores[i]
			r := &VerifiedPermissionsPolicyStore{
				svc:         svc,
				ID:          store.PolicyStoreId,
				ARN:         store.Arn,
				Description: store.Description,
				CreatedDate: store.CreatedDate,
			}

			details, err := svc.GetPolicyStore(ctx, &verifiedpermissions.GetPolicyStoreInput{
				PolicyStoreId: store.PolicyStoreId,
				Tags:          true,
			})
			if err != nil {
				opts.Logger.WithError(err).Warnf("unable to describe policy store: %s", *store.PolicyStoreId)
			} else {
				r.DeletionProtection = string(details.DeletionProtection)
				r.Tags = details.Tags
				r.validationSettings = details.ValidationSettings
			}

			resources = append(resources, r)
		}
	}

	return resources, nil
}

type VerifiedPermissionsPolicyStore struct {
	svc                VerifiedPermissionsClient
	settings           *libsettings.Setting
	validationSettings *vptypes.ValidationSettings
	ID                 *string
	ARN                *string
	Description        *string
	DeletionProtection string
	CreatedDate        *time.Time
	Tags               map[string]string
}

func (r *VerifiedPermissionsPolicyStore) Settings(setting *libsettings.Setting) {
	r.settings = setting
}

// Remove deletes the policy store. When deletion protection is on and the DisableDeletionProtection
// setting is enabled, protection is switched off first; otherwise the service rejects the deletion.
func (r *VerifiedPermissionsPolicyStore) Remove(ctx context.Context) error {
	if r.DeletionProtection == string(vptypes.DeletionProtectionEnabled) &&
		r.settings != nil && r.settings.GetBool("DisableDeletionProtection") {
		// UpdatePolicyStore requires the validation settings, so the current ones are sent back
		// unchanged together with the description.
		validation := r.validationSettings
		if validation == nil {
			validation = &vptypes.ValidationSettings{Mode: vptypes.ValidationModeOff}
		}

		if _, err := r.svc.UpdatePolicyStore(ctx, &verifiedpermissions.UpdatePolicyStoreInput{
			PolicyStoreId:      r.ID,
			ValidationSettings: validation,
			DeletionProtection: vptypes.DeletionProtectionDisabled,
			Description:        r.Description,
		}); err != nil {
			return err
		}
	}

	_, err := r.svc.DeletePolicyStore(ctx, &verifiedpermissions.DeletePolicyStoreInput{
		PolicyStoreId: r.ID,
	})
	return err
}

func (r *VerifiedPermissionsPolicyStore) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *VerifiedPermissionsPolicyStore) String() string {
	return *r.ID
}
