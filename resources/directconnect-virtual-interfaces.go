package resources

import (
	"context"
	"fmt"

	"github.com/aws/aws-sdk-go-v2/service/directconnect"
	directconnecttypes "github.com/aws/aws-sdk-go-v2/service/directconnect/types"

	"github.com/ekristen/libnuke/pkg/registry"
	"github.com/ekristen/libnuke/pkg/resource"
	"github.com/ekristen/libnuke/pkg/types"

	"github.com/ekristen/aws-nuke/v3/pkg/nuke"
)

const DirectConnectVirtualInterfaceResource = "DirectConnectVirtualInterface"

// DirectConnectVirtualInterfaceClient is the subset of the Direct Connect API used by the virtual
// interface lister and resource.
type DirectConnectVirtualInterfaceClient interface {
	DescribeVirtualInterfaces(ctx context.Context, params *directconnect.DescribeVirtualInterfacesInput,
		optFns ...func(*directconnect.Options)) (*directconnect.DescribeVirtualInterfacesOutput, error)
	DeleteVirtualInterface(ctx context.Context, params *directconnect.DeleteVirtualInterfaceInput,
		optFns ...func(*directconnect.Options)) (*directconnect.DeleteVirtualInterfaceOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     DirectConnectVirtualInterfaceResource,
		Scope:    nuke.Account,
		Resource: &DirectConnectVirtualInterface{},
		Lister:   &DirectConnectVirtualInterfaceLister{},
	})
}

type DirectConnectVirtualInterfaceLister struct {
	mockSvc DirectConnectVirtualInterfaceClient
}

func (l *DirectConnectVirtualInterfaceLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc DirectConnectVirtualInterfaceClient
	if l.mockSvc != nil {
		svc = l.mockSvc
	} else {
		svc = directconnect.NewFromConfig(*opts.Config)
	}

	var resources []resource.Resource

	params := &directconnect.DescribeVirtualInterfacesInput{}

	for {
		resp, err := svc.DescribeVirtualInterfaces(ctx, params)
		if err != nil {
			return nil, err
		}

		for i := range resp.VirtualInterfaces {
			vif := &resp.VirtualInterfaces[i]
			resources = append(resources, &DirectConnectVirtualInterface{
				svc:                    svc,
				ID:                     vif.VirtualInterfaceId,
				Name:                   vif.VirtualInterfaceName,
				Type:                   vif.VirtualInterfaceType,
				State:                  string(vif.VirtualInterfaceState),
				ConnectionID:           vif.ConnectionId,
				DirectConnectGatewayID: vif.DirectConnectGatewayId,
				VirtualGatewayID:       vif.VirtualGatewayId,
				Vlan:                   vif.Vlan,
				OwnerAccount:           vif.OwnerAccount,
				Tags:                   directConnectTags(vif.Tags),
			})
		}

		if resp.NextToken == nil {
			break
		}
		params.NextToken = resp.NextToken
	}

	return resources, nil
}

type DirectConnectVirtualInterface struct {
	svc                    DirectConnectVirtualInterfaceClient
	ID                     *string
	Name                   *string
	Type                   *string
	State                  string
	ConnectionID           *string
	DirectConnectGatewayID *string
	VirtualGatewayID       *string
	Vlan                   int32
	OwnerAccount           *string
	Tags                   map[string]string
}

func (r *DirectConnectVirtualInterface) Filter() error {
	switch directconnecttypes.VirtualInterfaceState(r.State) {
	case directconnecttypes.VirtualInterfaceStateDeleting,
		directconnecttypes.VirtualInterfaceStateDeleted,
		directconnecttypes.VirtualInterfaceStateRejected:
		return fmt.Errorf("virtual interface is %s", r.State)
	default:
		return nil
	}
}

func (r *DirectConnectVirtualInterface) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteVirtualInterface(ctx, &directconnect.DeleteVirtualInterfaceInput{
		VirtualInterfaceId: r.ID,
	})
	return err
}

func (r *DirectConnectVirtualInterface) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *DirectConnectVirtualInterface) String() string {
	return *r.ID
}
