package resources

import (
	"context"
	"fmt"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/vpclattice"
	vpclatticetypes "github.com/aws/aws-sdk-go-v2/service/vpclattice/types"

	"github.com/ekristen/libnuke/pkg/registry"
	"github.com/ekristen/libnuke/pkg/resource"
	"github.com/ekristen/libnuke/pkg/types"

	"github.com/ekristen/aws-nuke/v3/pkg/nuke"
)

const VPCLatticeServiceNetworkResourceAssociationResource = "VPCLatticeServiceNetworkResourceAssociation"

// VPCLatticeServiceNetworkResourceAssociationClient is the subset of the VPC Lattice API used by
// the service network resource association lister and resource.
type VPCLatticeServiceNetworkResourceAssociationClient interface {
	ListServiceNetworks(ctx context.Context, params *vpclattice.ListServiceNetworksInput,
		optFns ...func(*vpclattice.Options)) (*vpclattice.ListServiceNetworksOutput, error)
	ListServiceNetworkResourceAssociations(ctx context.Context,
		params *vpclattice.ListServiceNetworkResourceAssociationsInput,
		optFns ...func(*vpclattice.Options)) (*vpclattice.ListServiceNetworkResourceAssociationsOutput, error)
	DeleteServiceNetworkResourceAssociation(ctx context.Context,
		params *vpclattice.DeleteServiceNetworkResourceAssociationInput,
		optFns ...func(*vpclattice.Options)) (*vpclattice.DeleteServiceNetworkResourceAssociationOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     VPCLatticeServiceNetworkResourceAssociationResource,
		Scope:    nuke.Account,
		Resource: &VPCLatticeServiceNetworkResourceAssociation{},
		Lister:   &VPCLatticeServiceNetworkResourceAssociationLister{},
	})
}

type VPCLatticeServiceNetworkResourceAssociationLister struct {
	mockSvc VPCLatticeServiceNetworkResourceAssociationClient
}

func (l *VPCLatticeServiceNetworkResourceAssociationLister) List(
	ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc VPCLatticeServiceNetworkResourceAssociationClient
	if l.mockSvc != nil {
		svc = l.mockSvc
	} else {
		svc = vpclattice.NewFromConfig(*opts.Config)
	}

	networkIDs, err := vpcLatticeServiceNetworkIDs(ctx, svc)
	if err != nil {
		return nil, err
	}

	var resources []resource.Resource

	for _, networkID := range networkIDs {
		paginator := vpclattice.NewListServiceNetworkResourceAssociationsPaginator(svc,
			&vpclattice.ListServiceNetworkResourceAssociationsInput{
				ServiceNetworkIdentifier: networkID,
				MaxResults:               aws.Int32(100),
			})

		for paginator.HasMorePages() {
			resp, err := paginator.NextPage(ctx)
			if err != nil {
				return nil, err
			}

			for i := range resp.Items {
				item := &resp.Items[i]
				resources = append(resources, &VPCLatticeServiceNetworkResourceAssociation{
					svc:                       svc,
					ID:                        item.Id,
					ARN:                       item.Arn,
					Status:                    string(item.Status),
					ResourceConfigurationID:   item.ResourceConfigurationId,
					ResourceConfigurationName: item.ResourceConfigurationName,
					ServiceNetworkID:          item.ServiceNetworkId,
					ServiceNetworkName:        item.ServiceNetworkName,
					IsManagedAssociation:      item.IsManagedAssociation,
					CreatedBy:                 item.CreatedBy,
					CreatedAt:                 item.CreatedAt,
				})
			}
		}
	}

	return resources, nil
}

type VPCLatticeServiceNetworkResourceAssociation struct {
	svc                       VPCLatticeServiceNetworkResourceAssociationClient
	ID                        *string
	ARN                       *string
	Status                    string
	ResourceConfigurationID   *string
	ResourceConfigurationName *string
	ServiceNetworkID          *string
	ServiceNetworkName        *string
	IsManagedAssociation      *bool
	CreatedBy                 *string
	CreatedAt                 *time.Time
}

func (r *VPCLatticeServiceNetworkResourceAssociation) Filter() error {
	if aws.ToBool(r.IsManagedAssociation) {
		return fmt.Errorf("cannot delete a managed association")
	}
	if r.Status == string(vpclatticetypes.ServiceNetworkResourceAssociationStatusDeleteInProgress) {
		return fmt.Errorf("already deleting")
	}
	return nil
}

func (r *VPCLatticeServiceNetworkResourceAssociation) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteServiceNetworkResourceAssociation(ctx,
		&vpclattice.DeleteServiceNetworkResourceAssociationInput{
			ServiceNetworkResourceAssociationIdentifier: r.ID,
		})
	return err
}

func (r *VPCLatticeServiceNetworkResourceAssociation) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *VPCLatticeServiceNetworkResourceAssociation) String() string {
	return *r.ID
}
