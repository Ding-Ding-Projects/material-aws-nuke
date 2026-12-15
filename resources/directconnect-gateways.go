package resources

import (
	"context"
	"fmt"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/directconnect"
	directconnecttypes "github.com/aws/aws-sdk-go-v2/service/directconnect/types"

	"github.com/ekristen/libnuke/pkg/registry"
	"github.com/ekristen/libnuke/pkg/resource"
	"github.com/ekristen/libnuke/pkg/types"

	"github.com/ekristen/aws-nuke/v3/pkg/nuke"
)

const DirectConnectGatewayResource = "DirectConnectGateway"

// DirectConnectGatewayClient is the subset of the Direct Connect API used by the Direct Connect
// gateway lister and resource.
type DirectConnectGatewayClient interface {
	DescribeDirectConnectGateways(ctx context.Context, params *directconnect.DescribeDirectConnectGatewaysInput,
		optFns ...func(*directconnect.Options)) (*directconnect.DescribeDirectConnectGatewaysOutput, error)
	DeleteDirectConnectGateway(ctx context.Context, params *directconnect.DeleteDirectConnectGatewayInput,
		optFns ...func(*directconnect.Options)) (*directconnect.DeleteDirectConnectGatewayOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     DirectConnectGatewayResource,
		Scope:    nuke.Account,
		Resource: &DirectConnectGateway{},
		Lister:   &DirectConnectGatewayLister{},
		// Every attached virtual interface and gateway association must be removed first.
		DependsOn: []string{
			DirectConnectVirtualInterfaceResource,
			DirectConnectGatewayAssociationResource,
		},
	})
}

type DirectConnectGatewayLister struct {
	mockSvc DirectConnectGatewayClient
}

// List returns the account's Direct Connect gateways. A Direct Connect gateway is a global object,
// so every region reports the same gateways; the first successful delete removes it everywhere.
func (l *DirectConnectGatewayLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc DirectConnectGatewayClient
	if l.mockSvc != nil {
		svc = l.mockSvc
	} else {
		svc = directconnect.NewFromConfig(*opts.Config)
	}

	var resources []resource.Resource

	params := &directconnect.DescribeDirectConnectGatewaysInput{
		MaxResults: aws.Int32(100),
	}

	for {
		resp, err := svc.DescribeDirectConnectGateways(ctx, params)
		if err != nil {
			return nil, err
		}

		for i := range resp.DirectConnectGateways {
			gw := &resp.DirectConnectGateways[i]
			resources = append(resources, &DirectConnectGateway{
				svc:           svc,
				ID:            gw.DirectConnectGatewayId,
				Name:          gw.DirectConnectGatewayName,
				State:         string(gw.DirectConnectGatewayState),
				AmazonSideAsn: gw.AmazonSideAsn,
				OwnerAccount:  gw.OwnerAccount,
				Tags:          directConnectTags(gw.Tags),
				accountID:     aws.ToString(opts.AccountID),
			})
		}

		if resp.NextToken == nil {
			break
		}
		params.NextToken = resp.NextToken
	}

	return resources, nil
}

type DirectConnectGateway struct {
	svc           DirectConnectGatewayClient
	ID            *string
	Name          *string
	State         string
	AmazonSideAsn *int64
	OwnerAccount  *string
	Tags          map[string]string
	accountID     string
}

func (r *DirectConnectGateway) Filter() error {
	switch directconnecttypes.DirectConnectGatewayState(r.State) {
	case directconnecttypes.DirectConnectGatewayStateDeleting, directconnecttypes.DirectConnectGatewayStateDeleted:
		return fmt.Errorf("gateway is %s", r.State)
	}
	if owner := aws.ToString(r.OwnerAccount); owner != "" && r.accountID != "" && owner != r.accountID {
		return fmt.Errorf("owned by another account (%s)", owner)
	}
	return nil
}

func (r *DirectConnectGateway) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteDirectConnectGateway(ctx, &directconnect.DeleteDirectConnectGatewayInput{
		DirectConnectGatewayId: r.ID,
	})
	return err
}

func (r *DirectConnectGateway) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *DirectConnectGateway) String() string {
	if r.Name != nil && *r.Name != "" {
		return *r.Name
	}
	return *r.ID
}
