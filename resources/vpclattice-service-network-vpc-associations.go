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

const VPCLatticeServiceNetworkVpcAssociationResource = "VPCLatticeServiceNetworkVpcAssociation"

// VPCLatticeServiceNetworkVpcAssociationClient is the subset of the VPC Lattice API used by the
// service network VPC association lister and resource.
type VPCLatticeServiceNetworkVpcAssociationClient interface {
	ListServiceNetworks(ctx context.Context, params *vpclattice.ListServiceNetworksInput,
		optFns ...func(*vpclattice.Options)) (*vpclattice.ListServiceNetworksOutput, error)
	ListServiceNetworkVpcAssociations(ctx context.Context, params *vpclattice.ListServiceNetworkVpcAssociationsInput,
		optFns ...func(*vpclattice.Options)) (*vpclattice.ListServiceNetworkVpcAssociationsOutput, error)
	DeleteServiceNetworkVpcAssociation(ctx context.Context, params *vpclattice.DeleteServiceNetworkVpcAssociationInput,
		optFns ...func(*vpclattice.Options)) (*vpclattice.DeleteServiceNetworkVpcAssociationOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     VPCLatticeServiceNetworkVpcAssociationResource,
		Scope:    nuke.Account,
		Resource: &VPCLatticeServiceNetworkVpcAssociation{},
		Lister:   &VPCLatticeServiceNetworkVpcAssociationLister{},
	})
}

type VPCLatticeServiceNetworkVpcAssociationLister struct {
	mockSvc VPCLatticeServiceNetworkVpcAssociationClient
}

func (l *VPCLatticeServiceNetworkVpcAssociationLister) List(
	ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc VPCLatticeServiceNetworkVpcAssociationClient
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
		paginator := vpclattice.NewListServiceNetworkVpcAssociationsPaginator(svc,
			&vpclattice.ListServiceNetworkVpcAssociationsInput{
				ServiceNetworkIdentifier: networkID,
				MaxResults:               aws.Int32(100),
			})

		for paginator.HasMorePages() {
			resp, err := paginator.NextPage(ctx)
			if err != nil {
				return nil, err
			}

			for _, item := range resp.Items {
				resources = append(resources, &VPCLatticeServiceNetworkVpcAssociation{
					svc:                svc,
					ID:                 item.Id,
					ARN:                item.Arn,
					Status:             string(item.Status),
					VpcID:              item.VpcId,
					ServiceNetworkID:   item.ServiceNetworkId,
					ServiceNetworkName: item.ServiceNetworkName,
					CreatedBy:          item.CreatedBy,
					CreatedAt:          item.CreatedAt,
				})
			}
		}
	}

	return resources, nil
}

type VPCLatticeServiceNetworkVpcAssociation struct {
	svc                VPCLatticeServiceNetworkVpcAssociationClient
	ID                 *string
	ARN                *string
	Status             string
	VpcID              *string
	ServiceNetworkID   *string
	ServiceNetworkName *string
	CreatedBy          *string
	CreatedAt          *time.Time
}

func (r *VPCLatticeServiceNetworkVpcAssociation) Filter() error {
	if r.Status == string(vpclatticetypes.ServiceNetworkVpcAssociationStatusDeleteInProgress) {
		return fmt.Errorf("already deleting")
	}
	return nil
}

func (r *VPCLatticeServiceNetworkVpcAssociation) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteServiceNetworkVpcAssociation(ctx, &vpclattice.DeleteServiceNetworkVpcAssociationInput{
		ServiceNetworkVpcAssociationIdentifier: r.ID,
	})
	return err
}

func (r *VPCLatticeServiceNetworkVpcAssociation) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *VPCLatticeServiceNetworkVpcAssociation) String() string {
	return *r.ID
}
