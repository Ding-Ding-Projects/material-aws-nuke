package resources

import (
	"context"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/verifiedpermissions"
	vptypes "github.com/aws/aws-sdk-go-v2/service/verifiedpermissions/types"

	"github.com/ekristen/libnuke/pkg/registry"
	"github.com/ekristen/libnuke/pkg/resource"
	"github.com/ekristen/libnuke/pkg/types"

	"github.com/ekristen/aws-nuke/v3/pkg/nuke"
)

const VerifiedPermissionsPolicyStoreAliasResource = "VerifiedPermissionsPolicyStoreAlias"

func init() {
	registry.Register(&registry.Registration{
		Name:     VerifiedPermissionsPolicyStoreAliasResource,
		Scope:    nuke.Account,
		Resource: &VerifiedPermissionsPolicyStoreAlias{},
		Lister:   &VerifiedPermissionsPolicyStoreAliasLister{},
	})
}

type VerifiedPermissionsPolicyStoreAliasLister struct {
	mockSvc VerifiedPermissionsClient
}

func (l *VerifiedPermissionsPolicyStoreAliasLister) List(
	ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)
	svc := newVerifiedPermissionsClient(l.mockSvc, opts)

	var resources []resource.Resource

	paginator := verifiedpermissions.NewListPolicyStoreAliasesPaginator(svc,
		&verifiedpermissions.ListPolicyStoreAliasesInput{MaxResults: aws.Int32(50)})

	for paginator.HasMorePages() {
		resp, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for i := range resp.PolicyStoreAliases {
			alias := &resp.PolicyStoreAliases[i]
			resources = append(resources, &VerifiedPermissionsPolicyStoreAlias{
				svc:           svc,
				Name:          alias.AliasName,
				ARN:           alias.AliasArn,
				PolicyStoreID: alias.PolicyStoreId,
				State:         string(alias.State),
				CreatedAt:     alias.CreatedAt,
			})
		}
	}

	return resources, nil
}

type VerifiedPermissionsPolicyStoreAlias struct {
	svc           VerifiedPermissionsClient
	Name          *string
	ARN           *string
	PolicyStoreID *string
	State         string
	CreatedAt     *time.Time
}

// Remove deletes the alias outright. A soft delete would leave it in the PendingDeletion state,
// still holding the alias name, so a hard delete is used. Aliases already pending deletion are
// listed too, because a hard delete releases them immediately.
func (r *VerifiedPermissionsPolicyStoreAlias) Remove(ctx context.Context) error {
	_, err := r.svc.DeletePolicyStoreAlias(ctx, &verifiedpermissions.DeletePolicyStoreAliasInput{
		AliasName:    r.Name,
		DeletionMode: vptypes.DeletionModeHardDelete,
	})
	return err
}

func (r *VerifiedPermissionsPolicyStoreAlias) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *VerifiedPermissionsPolicyStoreAlias) String() string {
	return *r.Name
}
