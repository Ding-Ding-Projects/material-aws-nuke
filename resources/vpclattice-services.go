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

const VPCLatticeServiceResource = "VPCLatticeService"

// VPCLatticeServiceClient is the subset of the VPC Lattice API used by the service lister and resource.
type VPCLatticeServiceClient interface {
	ListServices(ctx context.Context, params *vpclattice.ListServicesInput,
		optFns ...func(*vpclattice.Options)) (*vpclattice.ListServicesOutput, error)
	DeleteService(ctx context.Context, params *vpclattice.DeleteServiceInput,
		optFns ...func(*vpclattice.Options)) (*vpclattice.DeleteServiceOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     VPCLatticeServiceResource,
		Scope:    nuke.Account,
		Resource: &VPCLatticeService{},
		Lister:   &VPCLatticeServiceLister{},
		// A service cannot be deleted while it is associated with a service network. Deleting the
		// service also deletes its listeners, listener rules, policies and access log subscriptions.
		DependsOn: []string{
			VPCLatticeServiceNetworkServiceAssociationResource,
		},
	})
}

type VPCLatticeServiceLister struct {
	mockSvc VPCLatticeServiceClient
}

func (l *VPCLatticeServiceLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc VPCLatticeServiceClient
	if l.mockSvc != nil {
		svc = l.mockSvc
	} else {
		svc = vpclattice.NewFromConfig(*opts.Config)
	}

	var resources []resource.Resource

	paginator := vpclattice.NewListServicesPaginator(svc, &vpclattice.ListServicesInput{
		MaxResults: aws.Int32(100),
	})

	for paginator.HasMorePages() {
		resp, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for _, item := range resp.Items {
			resources = append(resources, &VPCLatticeService{
				svc:              svc,
				ID:               item.Id,
				Name:             item.Name,
				ARN:              item.Arn,
				Status:           string(item.Status),
				CustomDomainName: item.CustomDomainName,
				OwnerAccountID:   vpcLatticeARNAccount(item.Arn),
				CreatedAt:        item.CreatedAt,
				accountID:        aws.ToString(opts.AccountID),
			})
		}
	}

	return resources, nil
}

type VPCLatticeService struct {
	svc              VPCLatticeServiceClient
	ID               *string
	Name             *string
	ARN              *string
	Status           string
	CustomDomainName *string
	OwnerAccountID   string
	CreatedAt        *time.Time
	accountID        string
}

func (r *VPCLatticeService) Filter() error {
	if r.Status == string(vpclatticetypes.ServiceStatusDeleteInProgress) {
		return fmt.Errorf("already deleting")
	}
	return vpcLatticeFilterShared(r.OwnerAccountID, r.accountID)
}

func (r *VPCLatticeService) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteService(ctx, &vpclattice.DeleteServiceInput{
		ServiceIdentifier: r.ID,
	})
	return err
}

func (r *VPCLatticeService) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *VPCLatticeService) String() string {
	return *r.Name
}
