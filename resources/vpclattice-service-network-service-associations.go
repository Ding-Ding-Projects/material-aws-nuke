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

const VPCLatticeServiceNetworkServiceAssociationResource = "VPCLatticeServiceNetworkServiceAssociation"

// VPCLatticeServiceNetworkServiceAssociationClient is the subset of the VPC Lattice API used by the
// service network service association lister and resource.
type VPCLatticeServiceNetworkServiceAssociationClient interface {
	ListServiceNetworks(ctx context.Context, params *vpclattice.ListServiceNetworksInput,
		optFns ...func(*vpclattice.Options)) (*vpclattice.ListServiceNetworksOutput, error)
	ListServiceNetworkServiceAssociations(ctx context.Context, params *vpclattice.ListServiceNetworkServiceAssociationsInput,
		optFns ...func(*vpclattice.Options)) (*vpclattice.ListServiceNetworkServiceAssociationsOutput, error)
	DeleteServiceNetworkServiceAssociation(ctx context.Context, params *vpclattice.DeleteServiceNetworkServiceAssociationInput,
		optFns ...func(*vpclattice.Options)) (*vpclattice.DeleteServiceNetworkServiceAssociationOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     VPCLatticeServiceNetworkServiceAssociationResource,
		Scope:    nuke.Account,
		Resource: &VPCLatticeServiceNetworkServiceAssociation{},
		Lister:   &VPCLatticeServiceNetworkServiceAssociationLister{},
	})
}

type VPCLatticeServiceNetworkServiceAssociationLister struct {
	mockSvc VPCLatticeServiceNetworkServiceAssociationClient
}

func (l *VPCLatticeServiceNetworkServiceAssociationLister) List(
	ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc VPCLatticeServiceNetworkServiceAssociationClient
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
		paginator := vpclattice.NewListServiceNetworkServiceAssociationsPaginator(svc,
			&vpclattice.ListServiceNetworkServiceAssociationsInput{
				ServiceNetworkIdentifier: networkID,
				MaxResults:               aws.Int32(100),
			})

		for paginator.HasMorePages() {
			resp, err := paginator.NextPage(ctx)
			if err != nil {
				return nil, err
			}

			for _, item := range resp.Items {
				resources = append(resources, &VPCLatticeServiceNetworkServiceAssociation{
					svc:                svc,
					ID:                 item.Id,
					ARN:                item.Arn,
					Status:             string(item.Status),
					ServiceID:          item.ServiceId,
					ServiceName:        item.ServiceName,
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

type VPCLatticeServiceNetworkServiceAssociation struct {
	svc                VPCLatticeServiceNetworkServiceAssociationClient
	ID                 *string
	ARN                *string
	Status             string
	ServiceID          *string
	ServiceName        *string
	ServiceNetworkID   *string
	ServiceNetworkName *string
	CreatedBy          *string
	CreatedAt          *time.Time
}

func (r *VPCLatticeServiceNetworkServiceAssociation) Filter() error {
	if r.Status == string(vpclatticetypes.ServiceNetworkServiceAssociationStatusDeleteInProgress) {
		return fmt.Errorf("already deleting")
	}
	return nil
}

func (r *VPCLatticeServiceNetworkServiceAssociation) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteServiceNetworkServiceAssociation(ctx, &vpclattice.DeleteServiceNetworkServiceAssociationInput{
		ServiceNetworkServiceAssociationIdentifier: r.ID,
	})
	return err
}

func (r *VPCLatticeServiceNetworkServiceAssociation) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *VPCLatticeServiceNetworkServiceAssociation) String() string {
	return *r.ID
}
