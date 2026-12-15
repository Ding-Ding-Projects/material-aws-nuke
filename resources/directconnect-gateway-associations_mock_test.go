package resources

import (
	"context"
	"testing"

	"github.com/gotidy/ptr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"github.com/aws/aws-sdk-go-v2/service/directconnect"
	directconnecttypes "github.com/aws/aws-sdk-go-v2/service/directconnect/types"
)

func Test_Mock_DirectConnectGatewayAssociation_List(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockDirectConnectClient)
	expectDirectConnectGateways(mockSvc)

	mockSvc.On("DescribeDirectConnectGatewayAssociations", mock.Anything,
		mock.MatchedBy(func(in *directconnect.DescribeDirectConnectGatewayAssociationsInput) bool {
			return *in.DirectConnectGatewayId == "dxgw-1" && in.NextToken == nil
		})).Return(&directconnect.DescribeDirectConnectGatewayAssociationsOutput{
		DirectConnectGatewayAssociations: []directconnecttypes.DirectConnectGatewayAssociation{{
			AssociationId:          ptr.String("assoc-1"),
			DirectConnectGatewayId: ptr.String("dxgw-1"),
			AssociationState:       directconnecttypes.DirectConnectGatewayAssociationStateAssociated,
			AssociatedGateway: &directconnecttypes.AssociatedGateway{
				Id:     ptr.String("tgw-1"),
				Type:   directconnecttypes.GatewayTypeTransitGateway,
				Region: ptr.String("us-east-2"),
			},
		}},
		NextToken: ptr.String(mockNextPageToken),
	}, nil).Once()
	mockSvc.On("DescribeDirectConnectGatewayAssociations", mock.Anything,
		mock.MatchedBy(func(in *directconnect.DescribeDirectConnectGatewayAssociationsInput) bool {
			return *in.DirectConnectGatewayId == "dxgw-1" && in.NextToken != nil && *in.NextToken == mockNextPageToken
		})).Return(&directconnect.DescribeDirectConnectGatewayAssociationsOutput{
		DirectConnectGatewayAssociations: []directconnecttypes.DirectConnectGatewayAssociation{{
			AssociationId:    ptr.String("assoc-2"),
			AssociationState: directconnecttypes.DirectConnectGatewayAssociationStateAssociated,
			AssociatedGateway: &directconnecttypes.AssociatedGateway{
				Id:     ptr.String("vgw-1"),
				Type:   directconnecttypes.GatewayTypeVirtualPrivateGateway,
				Region: ptr.String("eu-west-1"),
			},
		}},
	}, nil).Once()
	mockSvc.On("DescribeDirectConnectGatewayAssociations", mock.Anything,
		mock.MatchedBy(func(in *directconnect.DescribeDirectConnectGatewayAssociationsInput) bool {
			return *in.DirectConnectGatewayId == "dxgw-2"
		})).Return(&directconnect.DescribeDirectConnectGatewayAssociationsOutput{}, nil).Once()

	lister := DirectConnectGatewayAssociationLister{mockSvc: mockSvc}
	resources, err := lister.List(context.TODO(), testListerOpts)
	a.Nil(err)
	a.Len(resources, 2)

	first := resources[0].(*DirectConnectGatewayAssociation)
	a.Equal("tgw-1", *first.AssociatedGatewayID)
	a.Equal("transitGateway", first.AssociatedGatewayType)
	a.Nil(first.Filter())

	second := resources[1].(*DirectConnectGatewayAssociation)
	a.Equal("vgw-1", *second.AssociatedGatewayID)
	a.Equal("eu-west-1", second.AssociatedGatewayRegion)
	a.NotNil(second.Filter())
	mockSvc.AssertExpectations(t)
}

func Test_Mock_DirectConnectGatewayAssociation_Remove(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockDirectConnectClient)

	mockSvc.On("DeleteDirectConnectGatewayAssociation", mock.Anything,
		&directconnect.DeleteDirectConnectGatewayAssociationInput{
			AssociationId: ptr.String("assoc-1"),
		}).Return(&directconnect.DeleteDirectConnectGatewayAssociationOutput{}, nil).Once()

	r := DirectConnectGatewayAssociation{svc: mockSvc, ID: ptr.String("assoc-1")}
	a.Nil(r.Remove(context.TODO()))
	mockSvc.AssertExpectations(t)
}

func Test_DirectConnectGatewayAssociation_PropertiesAndFilter(t *testing.T) {
	a := assert.New(t)

	r := DirectConnectGatewayAssociation{
		ID:                      ptr.String("assoc-1"),
		DirectConnectGatewayID:  ptr.String("dxgw-1"),
		State:                   "disassociating",
		AssociatedGatewayID:     ptr.String("vgw-1"),
		AssociatedGatewayType:   "virtualPrivateGateway",
		AssociatedGatewayRegion: "us-east-2",
		currentRegion:           "us-east-2",
	}

	props := r.Properties()
	a.Equal("assoc-1", props.Get("ID"))
	a.Equal("dxgw-1", props.Get("DirectConnectGatewayID"))
	a.Equal("vgw-1", props.Get("AssociatedGatewayID"))
	a.Equal("virtualPrivateGateway", props.Get("AssociatedGatewayType"))
	a.Equal("assoc-1", r.String())
	a.NotNil(r.Filter())

	r.State = "associated"
	a.Nil(r.Filter())
}
