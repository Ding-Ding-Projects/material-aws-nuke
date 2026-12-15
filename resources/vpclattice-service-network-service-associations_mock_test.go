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

func Test_Mock_VPCLatticeServiceNetworkServiceAssociation_List(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockVPCLatticeClient)
	expectVPCLatticeServiceNetworks(mockSvc)

	mockSvc.On("ListServiceNetworkServiceAssociations", mock.Anything,
		mock.MatchedBy(func(in *vpclattice.ListServiceNetworkServiceAssociationsInput) bool {
			return *in.ServiceNetworkIdentifier == testServiceNetwork1 && in.NextToken == nil
		})).Return(&vpclattice.ListServiceNetworkServiceAssociationsOutput{
		Items: []vpclatticetypes.ServiceNetworkServiceAssociationSummary{{
			Id:               ptr.String("snsa-1"),
			ServiceId:        ptr.String("svc-1"),
			ServiceNetworkId: ptr.String(testServiceNetwork1),
			Status:           vpclatticetypes.ServiceNetworkServiceAssociationStatusActive,
		}},
		NextToken: ptr.String(mockNextPageToken),
	}, nil).Once()
	mockSvc.On("ListServiceNetworkServiceAssociations", mock.Anything,
		mock.MatchedBy(func(in *vpclattice.ListServiceNetworkServiceAssociationsInput) bool {
			return *in.ServiceNetworkIdentifier == testServiceNetwork1 && in.NextToken != nil && *in.NextToken == mockNextPageToken
		})).Return(&vpclattice.ListServiceNetworkServiceAssociationsOutput{
		Items: []vpclatticetypes.ServiceNetworkServiceAssociationSummary{{
			Id:               ptr.String("snsa-2"),
			ServiceNetworkId: ptr.String(testServiceNetwork1),
		}},
	}, nil).Once()
	mockSvc.On("ListServiceNetworkServiceAssociations", mock.Anything,
		mock.MatchedBy(func(in *vpclattice.ListServiceNetworkServiceAssociationsInput) bool {
			return *in.ServiceNetworkIdentifier == "sn-2"
		})).Return(&vpclattice.ListServiceNetworkServiceAssociationsOutput{
		Items: []vpclatticetypes.ServiceNetworkServiceAssociationSummary{{
			Id:               ptr.String("snsa-3"),
			ServiceNetworkId: ptr.String("sn-2"),
		}},
	}, nil).Once()

	lister := VPCLatticeServiceNetworkServiceAssociationLister{mockSvc: mockSvc}
	resources, err := lister.List(context.TODO(), testListerOpts)
	a.Nil(err)
	a.Len(resources, 3)
	a.Equal("snsa-3", *resources[2].(*VPCLatticeServiceNetworkServiceAssociation).ID)
	mockSvc.AssertExpectations(t)
}

func Test_Mock_VPCLatticeServiceNetworkServiceAssociation_Remove(t *testing.T) {
	a := assert.New(t)
	mockSvc := new(mockVPCLatticeClient)

	mockSvc.On("DeleteServiceNetworkServiceAssociation", mock.Anything,
		&vpclattice.DeleteServiceNetworkServiceAssociationInput{
			ServiceNetworkServiceAssociationIdentifier: ptr.String("snsa-1"),
		}).Return(&vpclattice.DeleteServiceNetworkServiceAssociationOutput{}, nil).Once()

	r := VPCLatticeServiceNetworkServiceAssociation{svc: mockSvc, ID: ptr.String("snsa-1")}
	a.Nil(r.Remove(context.TODO()))
	mockSvc.AssertExpectations(t)
}

func Test_VPCLatticeServiceNetworkServiceAssociation_PropertiesAndFilter(t *testing.T) {
	a := assert.New(t)

	r := VPCLatticeServiceNetworkServiceAssociation{
		ID:                 ptr.String("snsa-1"),
		Status:             "ACTIVE",
		ServiceID:          ptr.String("svc-1"),
		ServiceName:        ptr.String("service-1"),
		ServiceNetworkID:   ptr.String(testServiceNetwork1),
		ServiceNetworkName: ptr.String("network-1"),
		CreatedBy:          ptr.String("012345678901"),
	}

	props := r.Properties()
	a.Equal("snsa-1", props.Get("ID"))
	a.Equal("service-1", props.Get("ServiceName"))
	a.Equal("network-1", props.Get("ServiceNetworkName"))
	a.Equal("012345678901", props.Get("CreatedBy"))
	a.Equal("snsa-1", r.String())
	a.Nil(r.Filter())

	r.Status = string(vpclatticetypes.ServiceNetworkServiceAssociationStatusDeleteInProgress)
	a.NotNil(r.Filter())
}
