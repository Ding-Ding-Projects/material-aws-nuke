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

const VPCLatticeResourceConfigurationResource = "VPCLatticeResourceConfiguration"

// VPCLatticeResourceConfigurationClient is the subset of the VPC Lattice API used by the resource
// configuration lister and resource.
type VPCLatticeResourceConfigurationClient interface {
	ListResourceConfigurations(ctx context.Context, params *vpclattice.ListResourceConfigurationsInput,
		optFns ...func(*vpclattice.Options)) (*vpclattice.ListResourceConfigurationsOutput, error)
	DeleteResourceConfiguration(ctx context.Context, params *vpclattice.DeleteResourceConfigurationInput,
		optFns ...func(*vpclattice.Options)) (*vpclattice.DeleteResourceConfigurationOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     VPCLatticeResourceConfigurationResource,
		Scope:    nuke.Account,
		Resource: &VPCLatticeResourceConfiguration{},
		Lister:   &VPCLatticeResourceConfigurationLister{},
		DependsOn: []string{
			VPCLatticeServiceNetworkResourceAssociationResource,
		},
	})
}

type VPCLatticeResourceConfigurationLister struct {
	mockSvc VPCLatticeResourceConfigurationClient
}

func (l *VPCLatticeResourceConfigurationLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc VPCLatticeResourceConfigurationClient
	if l.mockSvc != nil {
		svc = l.mockSvc
	} else {
		svc = vpclattice.NewFromConfig(*opts.Config)
	}

	var resources []resource.Resource

	paginator := vpclattice.NewListResourceConfigurationsPaginator(svc, &vpclattice.ListResourceConfigurationsInput{
		MaxResults: aws.Int32(100),
	})

	for paginator.HasMorePages() {
		resp, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for i := range resp.Items {
			item := &resp.Items[i]
			resources = append(resources, &VPCLatticeResourceConfiguration{
				svc:               svc,
				ID:                item.Id,
				Name:              item.Name,
				ARN:               item.Arn,
				Type:              string(item.Type),
				Status:            string(item.Status),
				ResourceGatewayID: item.ResourceGatewayId,
				AmazonManaged:     item.AmazonManaged,
				OwnerAccountID:    vpcLatticeARNAccount(item.Arn),
				CreatedAt:         item.CreatedAt,
				accountID:         aws.ToString(opts.AccountID),
			})
		}
	}

	return resources, nil
}

type VPCLatticeResourceConfiguration struct {
	svc               VPCLatticeResourceConfigurationClient
	ID                *string
	Name              *string
	ARN               *string
	Type              string
	Status            string
	ResourceGatewayID *string
	AmazonManaged     *bool
	OwnerAccountID    string
	CreatedAt         *time.Time
	accountID         string
}

func (r *VPCLatticeResourceConfiguration) Filter() error {
	if aws.ToBool(r.AmazonManaged) {
		return fmt.Errorf("cannot delete an Amazon managed resource configuration")
	}
	if r.Status == string(vpclatticetypes.ResourceConfigurationStatusDeleteInProgress) {
		return fmt.Errorf("already deleting")
	}
	return vpcLatticeFilterShared(r.OwnerAccountID, r.accountID)
}

func (r *VPCLatticeResourceConfiguration) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteResourceConfiguration(ctx, &vpclattice.DeleteResourceConfigurationInput{
		ResourceConfigurationIdentifier: r.ID,
	})
	return err
}

func (r *VPCLatticeResourceConfiguration) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *VPCLatticeResourceConfiguration) String() string {
	return *r.Name
}
