package resources

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/vpclattice"

	"github.com/ekristen/libnuke/pkg/registry"
	"github.com/ekristen/libnuke/pkg/resource"
	"github.com/ekristen/libnuke/pkg/types"

	"github.com/ekristen/aws-nuke/v3/pkg/nuke"
)

const VPCLatticeServiceNetworkResource = "VPCLatticeServiceNetwork"

// VPCLatticeServiceNetworkClient is the subset of the VPC Lattice API used by the service network
// lister and resource.
type VPCLatticeServiceNetworkClient interface {
	ListServiceNetworks(ctx context.Context, params *vpclattice.ListServiceNetworksInput,
		optFns ...func(*vpclattice.Options)) (*vpclattice.ListServiceNetworksOutput, error)
	DeleteServiceNetwork(ctx context.Context, params *vpclattice.DeleteServiceNetworkInput,
		optFns ...func(*vpclattice.Options)) (*vpclattice.DeleteServiceNetworkOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     VPCLatticeServiceNetworkResource,
		Scope:    nuke.Account,
		Resource: &VPCLatticeServiceNetwork{},
		Lister:   &VPCLatticeServiceNetworkLister{},
		// A service network can only be deleted once no services, VPCs or resource configurations
		// are associated with it.
		DependsOn: []string{
			VPCLatticeServiceNetworkServiceAssociationResource,
			VPCLatticeServiceNetworkVpcAssociationResource,
			VPCLatticeServiceNetworkResourceAssociationResource,
		},
	})
}

type VPCLatticeServiceNetworkLister struct {
	mockSvc VPCLatticeServiceNetworkClient
}

func (l *VPCLatticeServiceNetworkLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc VPCLatticeServiceNetworkClient
	if l.mockSvc != nil {
		svc = l.mockSvc
	} else {
		svc = vpclattice.NewFromConfig(*opts.Config)
	}

	var resources []resource.Resource

	paginator := vpclattice.NewListServiceNetworksPaginator(svc, &vpclattice.ListServiceNetworksInput{
		MaxResults: aws.Int32(100),
	})

	for paginator.HasMorePages() {
		resp, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for _, item := range resp.Items {
			resources = append(resources, &VPCLatticeServiceNetwork{
				svc:            svc,
				ID:             item.Id,
				Name:           item.Name,
				ARN:            item.Arn,
				OwnerAccountID: vpcLatticeARNAccount(item.Arn),
				CreatedAt:      item.CreatedAt,
				accountID:      aws.ToString(opts.AccountID),
			})
		}
	}

	return resources, nil
}

type VPCLatticeServiceNetwork struct {
	svc            VPCLatticeServiceNetworkClient
	ID             *string
	Name           *string
	ARN            *string
	OwnerAccountID string
	CreatedAt      *time.Time
	accountID      string
}

// Filter skips service networks shared with this account by another account through AWS RAM.
func (r *VPCLatticeServiceNetwork) Filter() error {
	return vpcLatticeFilterShared(r.OwnerAccountID, r.accountID)
}

func (r *VPCLatticeServiceNetwork) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteServiceNetwork(ctx, &vpclattice.DeleteServiceNetworkInput{
		ServiceNetworkIdentifier: r.ID,
	})
	return err
}

func (r *VPCLatticeServiceNetwork) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *VPCLatticeServiceNetwork) String() string {
	return *r.Name
}

// vpcLatticeARNAccount returns the account ID field of a VPC Lattice ARN, or an empty string.
func vpcLatticeARNAccount(arn *string) string {
	if arn == nil {
		return ""
	}
	parts := strings.Split(*arn, ":")
	if len(parts) < 5 {
		return ""
	}
	return parts[4]
}

// vpcLatticeFilterShared returns an error when a resource is owned by an account other than the one
// being processed, which happens for service networks, services and resource configurations that
// are shared through AWS RAM. Only the owner can delete them.
func vpcLatticeFilterShared(owner, accountID string) error {
	if owner != "" && accountID != "" && owner != accountID {
		return fmt.Errorf("owned by another account (%s)", owner)
	}
	return nil
}

// vpcLatticeServiceNetworkIDs returns the IDs of every service network visible to the account. The
// association listers use it because the association APIs require a service network identifier.
func vpcLatticeServiceNetworkIDs(ctx context.Context, svc vpclattice.ListServiceNetworksAPIClient) ([]*string, error) {
	var ids []*string

	paginator := vpclattice.NewListServiceNetworksPaginator(svc, &vpclattice.ListServiceNetworksInput{
		MaxResults: aws.Int32(100),
	})

	for paginator.HasMorePages() {
		resp, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for _, item := range resp.Items {
			ids = append(ids, item.Id)
		}
	}

	return ids, nil
}
