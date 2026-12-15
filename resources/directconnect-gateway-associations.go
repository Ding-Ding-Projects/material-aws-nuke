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

const DirectConnectGatewayAssociationResource = "DirectConnectGatewayAssociation"

// DirectConnectGatewayAssociationClient is the subset of the Direct Connect API used by the gateway
// association lister and resource.
type DirectConnectGatewayAssociationClient interface {
	DescribeDirectConnectGateways(ctx context.Context, params *directconnect.DescribeDirectConnectGatewaysInput,
		optFns ...func(*directconnect.Options)) (*directconnect.DescribeDirectConnectGatewaysOutput, error)
	DescribeDirectConnectGatewayAssociations(ctx context.Context,
		params *directconnect.DescribeDirectConnectGatewayAssociationsInput,
		optFns ...func(*directconnect.Options)) (*directconnect.DescribeDirectConnectGatewayAssociationsOutput, error)
	DeleteDirectConnectGatewayAssociation(ctx context.Context,
		params *directconnect.DeleteDirectConnectGatewayAssociationInput,
		optFns ...func(*directconnect.Options)) (*directconnect.DeleteDirectConnectGatewayAssociationOutput, error)
}

func init() {
	registry.Register(&registry.Registration{
		Name:     DirectConnectGatewayAssociationResource,
		Scope:    nuke.Account,
		Resource: &DirectConnectGatewayAssociation{},
		Lister:   &DirectConnectGatewayAssociationLister{},
	})
}

type DirectConnectGatewayAssociationLister struct {
	mockSvc DirectConnectGatewayAssociationClient
}

// List returns the associations between the account's Direct Connect gateways and virtual private
// gateways or transit gateways. The association API requires a gateway, so the Direct Connect
// gateways are listed first.
func (l *DirectConnectGatewayAssociationLister) List(ctx context.Context, o interface{}) ([]resource.Resource, error) {
	opts := o.(*nuke.ListerOpts)

	var svc DirectConnectGatewayAssociationClient
	if l.mockSvc != nil {
		svc = l.mockSvc
	} else {
		svc = directconnect.NewFromConfig(*opts.Config)
	}

	var region string
	if opts.Region != nil {
		region = opts.Region.Name
	}

	var gatewayIDs []*string
	gwParams := &directconnect.DescribeDirectConnectGatewaysInput{
		MaxResults: aws.Int32(100),
	}
	for {
		resp, err := svc.DescribeDirectConnectGateways(ctx, gwParams)
		if err != nil {
			return nil, err
		}
		for i := range resp.DirectConnectGateways {
			gatewayIDs = append(gatewayIDs, resp.DirectConnectGateways[i].DirectConnectGatewayId)
		}
		if resp.NextToken == nil {
			break
		}
		gwParams.NextToken = resp.NextToken
	}

	var resources []resource.Resource

	for _, gatewayID := range gatewayIDs {
		params := &directconnect.DescribeDirectConnectGatewayAssociationsInput{
			DirectConnectGatewayId: gatewayID,
			MaxResults:             aws.Int32(100),
		}

		for {
			resp, err := svc.DescribeDirectConnectGatewayAssociations(ctx, params)
			if err != nil {
				return nil, err
			}

			for i := range resp.DirectConnectGatewayAssociations {
				assoc := &resp.DirectConnectGatewayAssociations[i]
				r := &DirectConnectGatewayAssociation{
					svc:                    svc,
					ID:                     assoc.AssociationId,
					DirectConnectGatewayID: assoc.DirectConnectGatewayId,
					State:                  string(assoc.AssociationState),
					currentRegion:          region,
				}
				if assoc.AssociatedGateway != nil {
					r.AssociatedGatewayID = assoc.AssociatedGateway.Id
					r.AssociatedGatewayType = string(assoc.AssociatedGateway.Type)
					r.AssociatedGatewayRegion = aws.ToString(assoc.AssociatedGateway.Region)
				}
				resources = append(resources, r)
			}

			if resp.NextToken == nil {
				break
			}
			params.NextToken = resp.NextToken
		}
	}

	return resources, nil
}

type DirectConnectGatewayAssociation struct {
	svc                     DirectConnectGatewayAssociationClient
	ID                      *string
	DirectConnectGatewayID  *string
	State                   string
	AssociatedGatewayID     *string
	AssociatedGatewayType   string
	AssociatedGatewayRegion string
	currentRegion           string
}

// Filter skips associations that are already going away, and associations whose virtual private
// gateway or transit gateway lives in another region. Direct Connect gateways are global, so every
// region reports every association; tying each one to its gateway's region removes it only once.
func (r *DirectConnectGatewayAssociation) Filter() error {
	switch directconnecttypes.DirectConnectGatewayAssociationState(r.State) {
	case directconnecttypes.DirectConnectGatewayAssociationStateDisassociating,
		directconnecttypes.DirectConnectGatewayAssociationStateDisassociated:
		return fmt.Errorf("association is %s", r.State)
	}
	if r.AssociatedGatewayRegion != "" && r.currentRegion != "" && r.AssociatedGatewayRegion != r.currentRegion {
		return fmt.Errorf("associated gateway is in region %s", r.AssociatedGatewayRegion)
	}
	return nil
}

func (r *DirectConnectGatewayAssociation) Remove(ctx context.Context) error {
	_, err := r.svc.DeleteDirectConnectGatewayAssociation(ctx, &directconnect.DeleteDirectConnectGatewayAssociationInput{
		AssociationId: r.ID,
	})
	return err
}

func (r *DirectConnectGatewayAssociation) Properties() types.Properties {
	return types.NewPropertiesFromStruct(r)
}

func (r *DirectConnectGatewayAssociation) String() string {
	return *r.ID
}
