package resources

import (
	"context"
	"testing"

	"github.com/gotidy/ptr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"github.com/aws/aws-sdk-go-v2/service/vpclattice"
	vpclatticetypes "github.com/aws/aws-sdk-go-v2/service/vpclattice/types"
)

func Test_Mock_VPCLatticeServiceNetworkVpcAssociation_List(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockVPCLatticeClient)
	expectVPCLatticeServiceNetworks(mockSvc)

	mockSvc.On("ListServiceNetworkVpcAssociations", mock.Anything,
		mock.MatchedBy(func(in *vpclattice.ListServiceNetworkVpcAssociationsInput) bool {
			return *in.ServiceNetworkIdentifier == "sn-1" && in.NextToken == nil
		})).Return(&vpclattice.ListServiceNetworkVpcAssociationsOutput{
		Items: []vpclatticetypes.ServiceNetworkVpcAssociationSummary{{
			Id:               ptr.String("snva-1"),
			VpcId:            ptr.String("vpc-1"),
			ServiceNetworkId: ptr.String("sn-1"),
		}},
		NextToken: ptr.String(mockNextPageToken),
	}, nil).Once()
	mockSvc.On("ListServiceNetworkVpcAssociations", mock.Anything,
		mock.MatchedBy(func(in *vpclattice.ListServiceNetworkVpcAssociationsInput) bool {
			return *in.ServiceNetworkIdentifier == "sn-1" && in.NextToken != nil && *in.NextToken == mockNextPageToken
		})).Return(&vpclattice.ListServiceNetworkVpcAssociationsOutput{
		Items: []vpclatticetypes.ServiceNetworkVpcAssociationSummary{{
			Id:    ptr.String("snva-2"),
			VpcId: ptr.String("vpc-2"),
		}},
	}, nil).Once()
	mockSvc.On("ListServiceNetworkVpcAssociations", mock.Anything,
		mock.MatchedBy(func(in *vpclattice.ListServiceNetworkVpcAssociationsInput) bool {
			return *in.ServiceNetworkIdentifier == "sn-2"
		})).Return(&vpclattice.ListServiceNetworkVpcAssociationsOutput{}, nil).Once()

	lister := VPCLatticeServiceNetworkVpcAssociationLister{mockSvc: mockSvc}
	resources, err := lister.List(context.TODO(), testListerOpts)
	a.Nil(err)
	a.Len(resources, 2)
	a.Equal("vpc-2", *resources[1].(*VPCLatticeServiceNetworkVpcAssociation).VpcID)
	mockSvc.AssertExpectations(t)
}

func Test_Mock_VPCLatticeServiceNetworkVpcAssociation_Remove(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockVPCLatticeClient)

	mockSvc.On("DeleteServiceNetworkVpcAssociation", mock.Anything,
		&vpclattice.DeleteServiceNetworkVpcAssociationInput{
			ServiceNetworkVpcAssociationIdentifier: ptr.String("snva-1"),
		}).Return(&vpclattice.DeleteServiceNetworkVpcAssociationOutput{}, nil).Once()

	r := VPCLatticeServiceNetworkVpcAssociation{svc: mockSvc, ID: ptr.String("snva-1")}
	a.Nil(r.Remove(context.TODO()))
	mockSvc.AssertExpectations(t)
}

func Test_VPCLatticeServiceNetworkVpcAssociation_PropertiesAndFilter(t *testing.T) {
	a := assert.New(t)

	r := VPCLatticeServiceNetworkVpcAssociation{
		ID:                 ptr.String("snva-1"),
		Status:             "ACTIVE",
		VpcID:              ptr.String("vpc-1"),
		ServiceNetworkID:   ptr.String("sn-1"),
		ServiceNetworkName: ptr.String("network-1"),
	}

	props := r.Properties()
	a.Equal("snva-1", props.Get("ID"))
	a.Equal("vpc-1", props.Get("VpcID"))
	a.Equal("sn-1", props.Get("ServiceNetworkID"))
	a.Equal("snva-1", r.String())
	a.Nil(r.Filter())

	r.Status = string(vpclatticetypes.ServiceNetworkVpcAssociationStatusDeleteInProgress)
	a.NotNil(r.Filter())
}
