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

const VPCLatticeTargetGroupResource = "VPCLatticeTargetGroup"

// VPCLatticeTargetGroupClient is the subset of the VPC Lattice API used by the target group lister
// and resource.
type VPCLatticeTargetGroupClient interface {
	ListTargetGroups(ctx context.Context, params *vpclattice.ListTargetGroupsInput,
		optFns ...func(*vpclattice.Options)) (*vpclattice.ListTargetGroupsOutput, error)
	DeleteTargetGroup(ctx context.Context, params *vpclattice.DeleteTargetGroupInput,
		optFns ...func(*vpclattice.Options)) (*vpclattice.DeleteTargetGroupOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     VPCLatticeTargetGroupResource,
		Scope:    nuke.Account,
		Resource: &VPCLatticeTargetGroup{},
		Lister:   &VPCLatticeTargetGroupLister{},
		// A target group cannot be deleted while a listener rule uses it. Listener rules are removed
		// together with their service.
		DependsOn: []string{
			VPCLatticeServiceResource,
		},
	})
}

type VPCLatticeTargetGroupLister struct {
	mockSvc VPCLatticeTargetGroupClient
}

func (l *VPCLatticeTargetGroupLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc VPCLatticeTargetGroupClient
	if l.mockSvc != nil {
		svc = l.mockSvc
	} else {
		svc = vpclattice.NewFromConfig(*opts.Config)
	}

	var resources []resource.Resource

	paginator := vpclattice.NewListTargetGroupsPaginator(svc, &vpclattice.ListTargetGroupsInput{
		MaxResults: aws.Int32(100),
	})

	for paginator.HasMorePages() {
		resp, err := paginator.NextPage(ctx)
		if err != nil {
			return nil, err
		}

		for i := range resp.Items {
			item := &resp.Items[i]
			resources = append(resources, &VPCLatticeTargetGroup{
				svc:       svc,
				ID:        item.Id,
				Name:      item.Name,
				ARN:       item.Arn,
				Type:      string(item.Type),
				Status:    string(item.Status),
				Protocol:  string(item.Protocol),
				Port:      item.Port,
				VpcID:     item.VpcIdentifier,
				CreatedAt: item.CreatedAt,
			})
		}
	}

	return resources, nil
}

type VPCLatticeTargetGroup struct {
	svc       VPCLatticeTargetGroupClient
	ID        *string
	Name      *string
	ARN       *string
	Type      string
	Status    string
	Protocol  string
	Port      *int32
	VpcID     *string
	CreatedAt *time.Time
}

func (r *VPCLatticeTargetGroup) Filter() error {
	if r.Status == string(vpclatticetypes.TargetGroupStatusDeleteInProgress) {
		return fmt.Errorf("already deleting")
	}
	return nil
}

func (r *VPCLatticeTargetGroup) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteTargetGroup(ctx, &vpclattice.DeleteTargetGroupInput{
		TargetGroupIdentifier: r.ID,
	})
	return err
}

func (r *VPCLatticeTargetGroup) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *VPCLatticeTargetGroup) String() string {
	return *r.Name
}
