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

const VPCLatticeResourceGatewayResource = "VPCLatticeResourceGateway"

// VPCLatticeResourceGatewayClient is the subset of the VPC Lattice API used by the resource gateway
// lister and resource.
type VPCLatticeResourceGatewayClient interface {
	ListResourceGateways(ctx context.Context, params *vpclattice.ListResourceGatewaysInput,
		optFns ...func(*vpclattice.Options)) (*vpclattice.ListResourceGatewaysOutput, error)
	DeleteResourceGateway(ctx context.Context, params *vpclattice.DeleteResourceGatewayInput,
		optFns ...func(*vpclattice.Options)) (*vpclattice.DeleteResourceGatewayOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     VPCLatticeResourceGatewayResource,
		Scope:    nuke.Account,
		Resource: &VPCLatticeResourceGateway{},
		Lister:   &VPCLatticeResourceGatewayLister{},
		// Resource configurations reference their resource gateway, so remove them first.
		DependsOn: []string{
			VPCLatticeResourceConfigurationResource,
		},
	})
}

type VPCLatticeResourceGatewayLister struct {
	mockSvc VPCLatticeResourceGatewayClient
}

func (l *VPCLatticeResourceGatewayLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc VPCLatticeResourceGatewayClient
	if l.mockSvc != nil {
		svc = l.mockSvc
	} else {
		svc = vpclattice.NewFromConfig(*opts.Config)
	}

	var resources []resource.Resource

	paginator := vpclattice.NewListResourceGatewaysPaginator(svc, &vpclattice.ListResourceGatewaysInput{
		MaxResults: aws.Int32(100),
	})

	for paginator.HasMorePages() {
		resp, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for i := range resp.Items {
			item := &resp.Items[i]
			resources = append(resources, &VPCLatticeResourceGateway{
				svc:       svc,
				ID:        item.Id,
				Name:      item.Name,
				ARN:       item.Arn,
				Status:    string(item.Status),
				VpcID:     item.VpcIdentifier,
				CreatedAt: item.CreatedAt,
			})
		}
	}

	return resources, nil
}

type VPCLatticeResourceGateway struct {
	svc       VPCLatticeResourceGatewayClient
	ID        *string
	Name      *string
	ARN       *string
	Status    string
	VpcID     *string
	CreatedAt *time.Time
}

func (r *VPCLatticeResourceGateway) Filter() error {
	if r.Status == string(vpclatticetypes.ResourceGatewayStatusDeleteInProgress) {
		return fmt.Errorf("already deleting")
	}
	return nil
}

func (r *VPCLatticeResourceGateway) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteResourceGateway(ctx, &vpclattice.DeleteResourceGatewayInput{
		ResourceGatewayIdentifier: r.ID,
	})
	return err
}

func (r *VPCLatticeResourceGateway) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *VPCLatticeResourceGateway) String() string {
	return *r.Name
}
